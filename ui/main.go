package main

import (
 "context"
 "crypto/rand"
 "crypto/sha256"
 "crypto/subtle"
 _ "embed"
 "encoding/hex"
 "encoding/json"
 "errors"
 "flag"
 "fmt"
 "io"
 "io/fs"
 "log"
 "net/http"
 "os"
 "os/exec"
 "path/filepath"
 "regexp"
 "sort"
 "strconv"
 "strings"
 "sync"
 "time"
)

//go:embed index.html
var page []byte

type Track struct {
 ID string
 Title string
 Album string
 Artist string
 Format string
 AlbumArtist string
 Genre string
 Date string
 TrackNumber string
 DiscNumber string
 Composer string
 SampleRate int
 Channels int
 Bits int
 Duration float64
 Bytes int64
 Cover bool
 path string
 cover string
}
type Config struct { Target string; Device string; Profile string }
func validProfile(s string)bool{return s==""||s=="balanced"||s=="quiet"||s=="pinned"}
type Status struct {
 Phase string
 Current *Track
 Queue []Track
 Verified bool
 Hardware string
 ProfileApplied string
 Message string
 Probe string
 ProbeAt string
 Started string
 Completed int
 QueueVersion uint64
}
type App struct {
 mu sync.Mutex
 root, dir, player, token, agentToken string
 tracks []Track
 cfg Config
 state Status
 busy, probing, importing bool
 collection Collection
 collectionError string
}
var targetRE=regexp.MustCompile("^[a-zA-Z0-9_][a-zA-Z0-9_.-]*@[a-zA-Z0-9][a-zA-Z0-9.-]*$")
func validTarget(s string)bool{return s=="local"||targetRE.MatchString(s)}
var deviceRE=regexp.MustCompile("^hw:[a-zA-Z0-9_=,.-]+$")

func scan(root string)([]Track,error){
 list:=[]Track{}
 err:=filepath.WalkDir(root,func(p string,d fs.DirEntry,e error)error{
  if e!=nil{return e}
  // Hidden entries include macOS "._*" resource forks, which are not audio.
  if p!=root&&strings.HasPrefix(d.Name(),"."){if d.IsDir(){return filepath.SkipDir};return nil}
  if d.IsDir() || d.Type()&os.ModeSymlink!=0 || !d.Type().IsRegular(){return nil}
  ext:=strings.ToLower(filepath.Ext(p)); if ext!=".wav" && ext!=".flac"{return nil}
  if len(list)>=30000{return errors.New("library exceeds 30000-track prototype limit")}
  rel,e:=filepath.Rel(root,p);if e!=nil{return e}
  parts:=strings.Split(rel,string(filepath.Separator))
  album,artist:="Unsorted","Unknown artist"
  if len(parts)>1{album=parts[len(parts)-2]}
  if len(parts)>2{artist=parts[len(parts)-3]}
  hash:=sha256.Sum256([]byte(rel)); inf,e:=d.Info();if e!=nil{return e}
  t:=Track{ID:hex.EncodeToString(hash[:16]),Title:strings.TrimSuffix(d.Name(),filepath.Ext(p)),Album:album,Artist:artist,Format:strings.ToUpper(ext[1:]),Bytes:inf.Size(),path:p}
  if ext==".flac"{enrichFLAC(&t)}
  for _,n:=range []string{"cover.jpg","folder.jpg","front.jpg","cover.png","folder.png"}{
   c:=filepath.Join(filepath.Dir(p),n);if info,e:=os.Lstat(c);e==nil&&info.Mode().IsRegular()&&info.Size()<10<<20{t.Cover=true;t.cover=c;break}
  }
  list=append(list,t);return nil
 })
 // Match the library UI grouping; disc/track tags take precedence over physical subfolders.
 sort.Slice(list,func(i,j int)bool{
  x,y:=list[i],list[j]
  artist:=func(t Track)string{if t.AlbumArtist!=""{return t.AlbumArtist};return t.Artist}
  if a,b:=artist(x),artist(y);a!=b{return a<b}
  if x.Album!=y.Album{return x.Album<y.Album}
  if a,b:=discOrder(x),discOrder(y);a!=b{return a<b}
  if a,b:=leadingNumber(x.TrackNumber),leadingNumber(y.TrackNumber);a!=b{return a<b}
  return x.path<y.path
 })
 return list,err
}
// leadingNumber reads tags such as "3" or "3/12"; missing or invalid is 0.
func leadingNumber(s string)int{
 s,_,_=strings.Cut(s,"/")
 n,e:=strconv.Atoi(strings.TrimSpace(s));if e!=nil||n<0{return 0}
 return n
}
func discOrder(t Track)int{if n:=leadingNumber(t.DiscNumber);n>0{return n};return 1}
func (a *App) find(id string)(Track,bool){for _,t:=range a.tracks{if t.ID==id{return t,true}};return Track{},false}
func reply(w http.ResponseWriter,v any){w.Header().Set("Content-Type","application/json");json.NewEncoder(w).Encode(v)}
func fail(w http.ResponseWriter,n int,s string){w.Header().Set("Content-Type","application/json");w.WriteHeader(n);reply(w,map[string]string{"error":s})}
func decode(w http.ResponseWriter,r *http.Request,v any)bool{
 r.Body=http.MaxBytesReader(w,r.Body,1<<20)
 if e:=json.NewDecoder(r.Body).Decode(v);e!=nil{fail(w,400,"invalid JSON");return false};return true
}
func (a *App) auth(h http.Handler)http.Handler{return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store")
 w.Header().Set("X-Content-Type-Options","nosniff")
 w.Header().Set("X-Frame-Options","DENY")
 w.Header().Set("Content-Security-Policy","default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; script-src 'self' 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'")
 u,p,ok:=r.BasicAuth()
 if !ok||u!="maos"||subtle.ConstantTimeCompare([]byte(p),[]byte(a.token))!=1{w.Header().Set("WWW-Authenticate", "Basic realm=\"mAOS\"");http.Error(w,"Login required",401);return}
 if r.Method!="GET" && r.Method!="HEAD" && (r.Method!="POST"||r.Header.Get("X-MAOS")!="1"){http.Error(w,"Invalid request",403);return}
 h.ServeHTTP(w,r)
})}
func (a *App) api(w http.ResponseWriter,r *http.Request){
 if strings.HasPrefix(r.URL.Path,"/api/import/"){a.importAPI(w,r);return}
 a.mu.Lock();defer a.mu.Unlock()
 switch r.URL.Path{
 case "/api/collection":
  if r.Method!="GET"{fail(w,405,"GET required");return};reply(w,struct{Collection;Error string}{a.collection,a.collectionError})
 case "/api/library":
  if r.Method!="GET"{fail(w,405,"GET required");return};reply(w,a.tracks)
 case "/api/status":
  if r.Method!="GET"{fail(w,405,"GET required");return};reply(w,struct{Status;Config Config;ScanningRoot string;Probing bool}{a.state,a.cfg,a.root,a.probing})
 case "/api/cover":
  if r.Method!="GET"{fail(w,405,"GET required");return}
  t,ok:=a.find(r.URL.Query().Get("id"));if !ok||!t.Cover{http.NotFound(w,r);return}
  if s,e:=os.Lstat(t.cover);e!=nil||!s.Mode().IsRegular()||s.Size()>=10<<20{http.NotFound(w,r);return}
  http.ServeFile(w,r,t.cover)
 default:
  if r.Method!="POST"{fail(w,405,"POST required");return}
  switch r.URL.Path{
  case "/api/favorite":
   if a.busy||a.importing||a.probing{fail(w,409,"Finish playback or current operation first");return}
   if a.collectionError!=""{fail(w,409,"Collection state unavailable; inspect state file");return}
   var req struct{ID string;Favorite bool};if !decode(w,r,&req){return}
   if _,ok:=a.find(req.ID);!ok{fail(w,404,"Unknown track");return}
   n:=cloneCollection(a.collection)
   if req.Favorite{n.Favorites[req.ID]=true}else{delete(n.Favorites,req.ID)}
   if len(n.Favorites)>maxFavorites{fail(w,400,"Favorites limit reached");return}
   if e:=saveCollection(a.dir,n);e!=nil{fail(w,500,"Could not save collection");return}
   a.collection=n;reply(w,n)
  case "/api/scan":
   if a.busy||a.probing||a.importing{fail(w,409,"Finish playback first");return}
   tracks,e:=scan(a.root);if e!=nil{fail(w,400,e.Error());return};a.tracks=tracks;reply(w,map[string]int{"count":len(tracks)})
  case "/api/config":
   if a.busy||a.probing||a.importing{fail(w,409,"Finish playback first");return}
   var c Config;if !decode(w,r,&c){return}
   if !validProfile(c.Profile){fail(w,400,"Unknown playback profile");return};if c.Profile==""{c.Profile="balanced"}
   if !validTarget(c.Target)||(c.Device!=""&&!deviceRE.MatchString(c.Device)){fail(w,400,"Use local or user@host; leave device empty until probe or use hw:CARD=ID,DEV=0");return}
   b,_:=json.Marshal(c);if e:=os.WriteFile(filepath.Join(a.dir,"config.json.tmp"),b,0600);e!=nil{fail(w,500,e.Error());return}
   if e:=os.Rename(filepath.Join(a.dir,"config.json.tmp"),filepath.Join(a.dir,"config.json"));e!=nil{fail(w,500,e.Error());return}
   a.cfg=c;a.state.Probe="";a.state.ProbeAt="";reply(w,c)
  case "/api/probe":
   if a.busy||a.probing||a.importing{fail(w,409,"Finish playback first");return}
   if !validTarget(a.cfg.Target){fail(w,400,"Configure endpoint first");return}
   a.probing=true;c:=a.cfg;go a.probe(c);reply(w,map[string]bool{"started":true})
  case "/api/enqueue":
   if a.probing||a.importing{fail(w,409,"Probe or import in progress");return}
   if !validTarget(a.cfg.Target)||!validProfile(a.cfg.Profile)||!deviceRE.MatchString(a.cfg.Device){fail(w,400,"Configure endpoint first");return}
   var req struct{IDs []string};if !decode(w,r,&req){return}
   if len(req.IDs)==0||len(req.IDs)+len(a.state.Queue)>500{fail(w,400,"Queue limit 500");return}
   items:=[]Track{};for _,id:=range req.IDs{t,ok:=a.find(id);if !ok{fail(w,404,"Unknown track");return};items=append(items,t)}
   a.state.Queue=append(a.state.Queue,items...);a.state.QueueVersion++
   if !a.busy{a.busy=true;a.state.Phase="QUEUED";go a.run()}
   reply(w,map[string]bool{"queued":true})
  case "/api/clear":
   a.state.Queue=[]Track{};a.state.QueueVersion++;reply(w,map[string]bool{"cleared":true})
  case "/api/remove":
   var req struct{Index int;ID string;Version *uint64};if !decode(w,r,&req){return}
   if req.Version==nil||*req.Version!=a.state.QueueVersion||req.Index<0||req.Index>=len(a.state.Queue)||a.state.Queue[req.Index].ID!=req.ID{fail(w,409,"Queue changed");return}
   a.state.Queue=append(a.state.Queue[:req.Index],a.state.Queue[req.Index+1:]...);a.state.QueueVersion++;reply(w,map[string]bool{"removed":true})
  default:http.NotFound(w,r)
  }
 }
}
func (a *App) probe(c Config){
 ctx,cancel:=context.WithTimeout(context.Background(),12*time.Second);defer cancel()
 var out []byte;var e error
 if c.Target=="local"{out,e=exec.CommandContext(ctx,"aplay","-l").CombinedOutput()}else{out,e=exec.CommandContext(ctx,"ssh","-T","-o","BatchMode=yes","-o","StrictHostKeyChecking=yes","-o","ConnectTimeout=5",c.Target,"aplay -l && cat /proc/asound/cards").CombinedOutput()}
 a.mu.Lock();defer a.mu.Unlock();a.probing=false
 if e!=nil{a.state.Probe="Probe failed: "+e.Error()+"\n"+string(out)}else{a.state.Probe=string(out)}
 a.state.ProbeAt=time.Now().Format(time.RFC3339)
}
type capture struct{ a *App; tail, pending string }
func (c *capture) Write(p []byte)(int,error){
 c.a.mu.Lock();defer c.a.mu.Unlock()
 c.tail+=string(p);if len(c.tail)>8192{c.tail=c.tail[len(c.tail)-8192:]}
 c.pending+=string(p)
 for {
  i:=strings.IndexByte(c.pending,'\n');if i<0{break}
  line:=strings.TrimSuffix(c.pending[:i],"\r");c.pending=c.pending[i+1:]
  if strings.HasPrefix(line,"verified WAV SHA256="){c.a.state.Verified=true;if c.a.state.Phase=="STAGING"{c.a.state.Phase="OPENING DAC"}}
  if strings.HasPrefix(line,"mAOS profile="){c.a.state.ProfileApplied=line}
  if strings.HasPrefix(line,"mAOS hardware PCM "){c.a.state.Hardware=line;c.a.state.Phase="PLAYBACK SESSION"}
  if strings.HasPrefix(line,"mAOS baseline ALSA playback starting"){c.a.state.Phase="PLAYBACK SESSION"}
 }
 if len(c.pending)>8192{c.pending=c.pending[len(c.pending)-8192:]}
 c.a.state.Message=c.tail
 return len(p),nil
}
func (a *App) run(){
 for {
  a.mu.Lock()
  if len(a.state.Queue)==0{a.busy=false;a.state.Current=nil;if a.state.Phase!="ERROR"{a.state.Phase="IDLE"};a.mu.Unlock();return}
  t:=a.state.Queue[0];a.state.Queue=a.state.Queue[1:];a.state.QueueVersion++;a.state.Current=&t;a.state.Phase="STAGING";a.state.Verified=false;a.state.Hardware="";a.state.ProfileApplied="";a.state.Message="";a.state.Started=time.Now().Format(time.RFC3339);cfg:=a.cfg
  a.mu.Unlock()
  // Reject media replaced with symlink after scanning. Trusted read-only music mount expected.
  inf,e:=os.Lstat(t.path)
  if e==nil&&!inf.Mode().IsRegular(){e=errors.New("media is not a regular file")}
  if e==nil{
   args:=[]string{cfg.Target,cfg.Device,t.path};if cfg.Profile!=""&&cfg.Profile!="balanced"{args=append(args,cfg.Profile)}
   cmd:=exec.Command(a.player,args...);cap:=&capture{a:a}
   cmd.Stdout=io.Discard;cmd.Stderr=cap;e=cmd.Run()
  }
  a.mu.Lock()
  if e!=nil{a.state.Phase="ERROR";a.state.Message+="\n"+e.Error();a.state.Queue=[]Track{};a.state.QueueVersion++;a.state.Current=nil;a.busy=false;a.mu.Unlock();return}
  a.state.Completed++;a.recordCompleted(t);a.state.Current=nil;a.state.Phase="COMPLETED";a.mu.Unlock()
 }
}
func main(){
 addr:=flag.String("listen","127.0.0.1:8080","HTTP address; use trusted LAN only")
 root:=flag.String("music","/mnt/music","music root")
 dir:=flag.String("state","/root/.maos-ui","private state directory")
 initAgent:=flag.Bool("init-agent-token",false,"Create read-only agent credential locally and exit")
 player:=flag.String("player","/usr/local/bin/microaudio-play","player script")
 flag.Parse()
 if e:=os.MkdirAll(*dir,0700);e!=nil{log.Fatal(e)}
 if *initAgent{if e:=initAgentToken(*dir);e!=nil{log.Fatal(e)};fmt.Println("Agent token created; restart UI to enable.");return}
 agentToken,e:=readAgentToken(*dir);if e!=nil{log.Fatal(e)}
 tokenPath:=filepath.Join(*dir,"token");b,e:=os.ReadFile(tokenPath)
 if os.IsNotExist(e){x:=make([]byte,24);if _,e=rand.Read(x);e!=nil{log.Fatal(e)};b=[]byte(hex.EncodeToString(x));if e=os.WriteFile(tokenPath,b,0600);e!=nil{log.Fatal(e)}}else if e!=nil{log.Fatal(e)}
 token:=strings.TrimSpace(string(b));if len(token)<32{log.Fatal("invalid token")}
 abs,e:=filepath.Abs(*root);if e!=nil{log.Fatal(e)}
 a:=&App{root:abs,dir:*dir,player:*player,token:token,agentToken:agentToken,cfg:Config{Target:"root@10.77.0.2"},state:Status{Phase:"IDLE",Queue:[]Track{}},tracks:[]Track{}}
 if b,e:=os.ReadFile(filepath.Join(*dir,"config.json"));e==nil{if json.Unmarshal(b,&a.cfg)!=nil||!validTarget(a.cfg.Target)||!validProfile(a.cfg.Profile)||(a.cfg.Device!=""&&!deviceRE.MatchString(a.cfg.Device)){a.cfg=Config{Target:"root@10.77.0.2"}}}
 a.collection,e=loadCollection(*dir);if e!=nil{a.collection=emptyCollection();a.collectionError=e.Error();log.Printf("collection disabled: %v",e)}
 if t,e:=scan(abs);e==nil{a.tracks=t}else{a.state.Message=e.Error()}
 mux:=http.NewServeMux();mux.HandleFunc("/api/",a.api);mux.HandleFunc("/",func(w http.ResponseWriter,r *http.Request){if r.URL.Path!="/"||r.Method!="GET"{http.NotFound(w,r);return};w.Header().Set("Content-Type","text/html; charset=utf-8");w.Write(page)})
 fmt.Printf("mAOS UI %s; username maos; password file %s\n",*addr,tokenPath)
 log.Fatal((&http.Server{Addr:*addr,Handler:http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){if strings.HasPrefix(r.URL.Path,"/api/agent/"){a.agentAPI(w,r);return};a.auth(mux).ServeHTTP(w,r)}),ReadHeaderTimeout:5*time.Second,ReadTimeout:15*time.Second,WriteTimeout:60*time.Second,IdleTimeout:60*time.Second,MaxHeaderBytes:16384}).ListenAndServe())
}
