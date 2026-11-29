package main
import (
 "os"
 "path/filepath"
 "testing"
 "net/http"
 "net/http/httptest"
 "strings"
)
func TestScan(t *testing.T){
 root:=t.TempDir();album:=filepath.Join(root,"Artist","Album")
 if e:=os.MkdirAll(album,0700);e!=nil{t.Fatal(e)}
 for _,n:=range []string{"01.flac","02.WAV","cover.jpg","notes.txt"}{if e:=os.WriteFile(filepath.Join(album,n),[]byte("test"),0600);e!=nil{t.Fatal(e)}}
 if e:=os.Symlink(filepath.Join(album,"01.flac"),filepath.Join(album,"link.flac"));e!=nil{t.Fatal(e)}
 tracks,e:=scan(root);if e!=nil||len(tracks)!=2{t.Fatalf("scan: %v %v",tracks,e)}
 if tracks[0].Artist!="Artist"||tracks[0].Album!="Album"||!tracks[0].Cover||tracks[0].ID==tracks[1].ID{t.Fatalf("metadata: %+v",tracks)}
}
func TestAuthenticationAndConfig(t *testing.T){
 a:=&App{dir:t.TempDir(),login:testLogin(),state:Status{Queue:[]Track{}}}
 h:=a.auth(http.HandlerFunc(a.api))
 for _,tc:=range []struct{auth,header bool; body string; want int}{
 {false,false,"{}",401},
 {true,false,"{}",403},
 {true,true,"{\"Target\":\"-bad\",\"Device\":\"hw:0\"}",400},
 {true,true,"{\"Target\":\"root@192.168.1.10\",\"Device\":\"hw:CARD=DAC,DEV=0\"}",200},
 }{
  r:=httptest.NewRequest("POST","/api/config",strings.NewReader(tc.body));r.Host="10.0.0.1:8080";if tc.auth{r.SetBasicAuth("maos",a.login.Password)};if tc.header{r.Header.Set("X-MAOS","1")}
  w:=httptest.NewRecorder();h.ServeHTTP(w,r);if w.Code!=tc.want{t.Fatalf("status %d want %d",w.Code,tc.want)}
 }
 if a.cfg.Target!="root@192.168.1.10"{t.Fatal("config not persisted")}
}
func flacWithTags(tags ...string)[]byte{
 le:=func(n int)[]byte{return []byte{byte(n),byte(n>>8),byte(n>>16),byte(n>>24)}}
 c:=append(le(0),le(len(tags))...)
 for _,s:=range tags{c=append(c,le(len(s))...);c=append(c,s...)}
 return append([]byte{'f','L','a','C',132,0,byte(len(c)>>8),byte(len(c))},c...)
}
func TestScanSkipsHiddenAndOrdersByTags(t *testing.T){
 root:=t.TempDir();album:=filepath.Join(root,"Artist","Album")
 for _,d:=range []string{album,filepath.Join(root,".Trashes")}{if e:=os.MkdirAll(d,0700);e!=nil{t.Fatal(e)}}
 for p,b:=range map[string][]byte{
  filepath.Join(album,"a.flac"):flacWithTags("TITLE=ten","TRACKNUMBER=10"),
  filepath.Join(album,"b.flac"):flacWithTags("TITLE=two","TRACKNUMBER=2/10"),
  filepath.Join(album,"c.flac"):flacWithTags("TITLE=disc2","DISCNUMBER=2","TRACKNUMBER=1"),
  filepath.Join(album,"._a.flac"):[]byte("resource fork"),
  filepath.Join(root,".Trashes","old.wav"):[]byte("x"),
 }{if e:=os.WriteFile(p,b,0600);e!=nil{t.Fatal(e)}}
 tracks,e:=scan(root);if e!=nil{t.Fatal(e)}
 got:=[]string{};for _,v:=range tracks{got=append(got,v.Title)}
 if strings.Join(got,",")!="two,ten,disc2"{t.Fatalf("order or hidden files: %v",got)}
}

func TestProbeConfigurationWithoutDevice(t *testing.T){
 a:=&App{dir:t.TempDir(),login:testLogin()}
 r:=httptest.NewRequest("POST","/api/config",strings.NewReader("{\"Target\":\"root@10.77.0.2\",\"Device\":\"\"}"))
 r.Host="10.0.0.1:8080";r.SetBasicAuth("maos",a.login.Password);r.Header.Set("X-MAOS","1")
 w:=httptest.NewRecorder();a.auth(http.HandlerFunc(a.api)).ServeHTTP(w,r)
 if w.Code!=200||a.cfg.Target!="root@10.77.0.2"||a.cfg.Device!=""{t.Fatalf("probe setup: %d %+v",w.Code,a.cfg)}
 r=httptest.NewRequest("POST","/api/enqueue",strings.NewReader("{\"IDs\":[\"unused\"]}"))
 w=httptest.NewRecorder();a.api(w,r)
 if w.Code!=400{t.Fatalf("playback accepted without hardware device: %d",w.Code)}
}
func TestCaptureSplitDiagnostics(t *testing.T){
 a:=&App{state:Status{Phase:"STAGING"}}
 c:=&capture{a:a}
 c.Write([]byte("verified WAV SHA"))
 if a.state.Verified{t.Fatal("partial marker accepted")}
 c.Write([]byte("256=abc bytes=64\nmAOS hardware PCM rate=44100"))
 if !a.state.Verified||a.state.Phase!="OPENING DAC"||a.state.Hardware!=""{t.Fatalf("state: %+v",a.state)}
 c.Write([]byte(" channels=2\npartial next line"))
 if a.state.Phase!="PLAYBACK SESSION"||a.state.Hardware!="mAOS hardware PCM rate=44100 channels=2"{t.Fatalf("split line lost: %+v",a.state)}
}
func TestTaggedDiscsAcrossFolders(t *testing.T){
 root:=t.TempDir()
 for _,f:=range []struct{dir,disc,title string}{{"CD 10","10","ten"},{"CD 2","2","two"},{"CD 1","1","one"}}{
  p:=filepath.Join(root,"Artist","Album",f.dir);if e:=os.MkdirAll(p,0700);e!=nil{t.Fatal(e)}
  if e:=os.WriteFile(filepath.Join(p,"track.flac"),flacWithTags("ALBUM=Album","ALBUMARTIST=Artist","DISCNUMBER="+f.disc,"TRACKNUMBER=1","TITLE="+f.title),0600);e!=nil{t.Fatal(e)}
 }
 tracks,e:=scan(root);if e!=nil{t.Fatal(e)}
 got:=[]string{};for _,v:=range tracks{got=append(got,v.Title)}
 if strings.Join(got,",")!="one,two,ten"{t.Fatalf("cross-folder disc order: %v",got)}
}

func TestQueueRemovalVersion(t *testing.T){
 a:=&App{state:Status{Queue:[]Track{{ID:"a"},{ID:"b"}},QueueVersion:4}}
 for _,tc:=range []struct{body string;status int}{{"{\"Index\":0,\"ID\":\"a\",\"Version\":3}",409},{"{\"Index\":0,\"ID\":\"b\",\"Version\":4}",409},{"{\"Index\":0,\"ID\":\"a\"}",409},{"{\"Index\":0,\"ID\":\"a\",\"Version\":4}",200}}{
  r:=httptest.NewRequest("POST","/api/remove",strings.NewReader(tc.body));w:=httptest.NewRecorder();a.api(w,r);if w.Code!=tc.status{t.Fatalf("%s: %d",tc.body,w.Code)}
 }
 if len(a.state.Queue)!=1||a.state.Queue[0].ID!="b"||a.state.QueueVersion!=5{t.Fatal(a.state)}
}
func TestFavoriteIdlePolicy(t *testing.T){
 a:=&App{dir:t.TempDir(),tracks:[]Track{{ID:"a"}},collection:emptyCollection(),busy:true}
 req:=func()*http.Request{return httptest.NewRequest("POST","/api/favorite",strings.NewReader("{\"ID\":\"a\",\"Favorite\":true}"))}
 w:=httptest.NewRecorder();a.api(w,req());if w.Code!=409{t.Fatal(w.Code)}
 a.busy=false;w=httptest.NewRecorder();a.api(w,req());if w.Code!=200||!a.collection.Favorites["a"]{t.Fatal(w.Code)}
}

func TestProfileValidation(t *testing.T){
 a:=&App{dir:t.TempDir()}
 for _,tc:=range []struct{profile string;code int}{{"balanced",200},{"quiet",200},{"pinned",200},{"invalid",400},{"quiet; reboot",400}}{
  body:="{\"Target\":\"local\",\"Device\":\"hw:0\",\"Profile\":\""+tc.profile+"\"}"
  r:=httptest.NewRequest("POST","/api/config",strings.NewReader(body));w:=httptest.NewRecorder();a.api(w,r)
  if w.Code!=tc.code{t.Fatalf("%q got %d",tc.profile,w.Code)}
 }
 if a.cfg.Profile!="pinned"{t.Fatal("invalid profile replaced config")}
}
