package main

import (
 "crypto/rand"
 "crypto/subtle"
 "encoding/hex"
 "errors"
 "io"
 "net/http"
 "os"
 "path/filepath"
 "runtime"
 "strconv"
 "strings"
)

// Agent access is disabled unless the owner creates an independent token locally.
// It never inherits UI administrator privileges and does not probe the endpoint.
func initAgentToken(dir string) error {
 b:=make([]byte,32);if _,e:=rand.Read(b);e!=nil{return e}
 f,e:=os.OpenFile(filepath.Join(dir,"agent-token"),os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if e!=nil{return e}
 _,e=f.WriteString(hex.EncodeToString(b)+"\n");ce:=f.Close();if e!=nil{return e};return ce
}
func readAgentToken(dir string)(string,error){
 p:=filepath.Join(dir,"agent-token")
 s,e:=os.Lstat(p);if os.IsNotExist(e){return "",nil};if e!=nil{return "",e}
 if !s.Mode().IsRegular()||s.Mode().Perm()&0077!=0||s.Size()>128{return "",errors.New("agent-token must be private regular file")}
 f,e:=os.Open(p);if e!=nil{return "",e};defer f.Close()
 b,e:=io.ReadAll(io.LimitReader(f,129));if e!=nil{return "",e}
 token:=strings.TrimSpace(string(b));x,e:=hex.DecodeString(token);if e!=nil||len(x)!=32{return "",errors.New("invalid agent token")};return token,nil
}
type AgentTrack struct {
 ID string
 Title string
 Artist string
 Album string
 Format string
 SampleRate int
 Bits int
 Duration float64
}
func agentTrack(t Track) AgentTrack{return AgentTrack{t.ID,t.Title,t.Artist,t.Album,t.Format,t.SampleRate,t.Bits,t.Duration}}
func (a *App) agentAPI(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store")
 w.Header().Set("X-Content-Type-Options","nosniff")
 if a.agentToken==""{http.NotFound(w,r);return}
 u,p,ok:=r.BasicAuth()
 if !ok||u!="maos-agent"||subtle.ConstantTimeCompare([]byte(p),[]byte(a.agentToken))!=1{fail(w,401,"Agent authorization required");return}
 if r.Method!="GET"{fail(w,405,"Read-only API");return}
 a.mu.Lock();defer a.mu.Unlock()
 switch r.URL.Path {
 case "/api/agent/health":
  mode:="separated";if a.cfg.Target=="local"{mode="direct"}
  reply(w,map[string]any{"schema":1,"architecture":runtime.GOARCH,"phase":a.state.Phase,"mode":mode,"device_configured":deviceRE.MatchString(a.cfg.Device),"track_count":len(a.tracks),"queued":len(a.state.Queue),"completed_this_boot":a.state.Completed,"importing":a.importing,"probing":a.probing,"probe_at":a.state.ProbeAt,"staged_bytes_verified":a.state.Verified,"alsa_parameters":a.state.Hardware,"requested_profile":a.cfg.Profile,"applied_profile":a.state.ProfileApplied,"analog_measurement":nil,"endpoint_live_probe":false,"capabilities":[]string{"health","playback","search"}})
 case "/api/agent/playback":
  var current *AgentTrack
  if a.state.Current!=nil{v:=agentTrack(*a.state.Current);current=&v}
  reply(w,map[string]any{"phase":a.state.Phase,"current":current,"queued":len(a.state.Queue),"started_at":a.state.Started,"position_seconds":nil,"output_samples_verified":false})
 case "/api/agent/search":
  q:=strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")));if len(q)>256{fail(w,400,"Query too long");return}
  n:=20;if raw:=r.URL.Query().Get("limit");raw!=""{v,e:=strconv.Atoi(raw);if e!=nil||v<1||v>50{fail(w,400,"Limit must be 1..50");return};n=v}
  rows:=[]AgentTrack{}
  for _,t:=range a.tracks{
   if strings.Contains(strings.ToLower(t.Title+" "+t.Artist+" "+t.Album+" "+t.AlbumArtist+" "+t.Composer+" "+t.Genre),q){rows=append(rows,agentTrack(t));if len(rows)==n{break}}
  }
  reply(w,map[string]any{"tracks":rows,"limit":n,"metadata_is_untrusted":true})
 default:http.NotFound(w,r)
 }
}
