package main

import (
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

func TestAgentIsolation(t *testing.T){
 a:=&App{login:testLogin(),agentToken:strings.Repeat("b",64),tracks:[]Track{{ID:"1",Title:"Jazz",path:"/secret/path",cover:"/secret/art"}},state:Status{Phase:"IDLE",Message:"secret log"}}
 for _,tc:=range []struct{method,path,user,token string;code int}{
  {"GET","/api/agent/health","maos",a.login.Password,401},
  {"GET","/api/agent/health","maos-agent",a.agentToken,200},
  {"POST","/api/agent/health","maos-agent",a.agentToken,405},
  {"GET","/api/agent/search?q=jazz&limit=1","maos-agent",a.agentToken,200},
  {"GET","/api/agent/search?limit=51","maos-agent",a.agentToken,400},
  {"GET","/api/agent/anything","maos-agent",a.agentToken,404},
 }{
  r:=httptest.NewRequest(tc.method,tc.path,nil);r.SetBasicAuth(tc.user,tc.token)
  w:=httptest.NewRecorder();a.agentAPI(w,r)
  if w.Code!=tc.code{t.Fatalf("%s: %d != %d",tc.path,w.Code,tc.code)}
  if strings.Contains(w.Body.String(),"/secret/")||strings.Contains(w.Body.String(),"secret log"){t.Fatal("private path/log leaked")}
 }
 r:=httptest.NewRequest("POST","/api/clear",nil);r.Host="10.0.0.1:8080";r.SetBasicAuth("maos-agent",a.agentToken);r.Header.Set("X-MAOS","1")
 w:=httptest.NewRecorder();a.auth(http.HandlerFunc(a.api)).ServeHTTP(w,r);if w.Code!=401{t.Fatal("agent got UI access")}
 a.agentToken="";w=httptest.NewRecorder();a.agentAPI(w,httptest.NewRequest("GET","/api/agent/health",nil));if w.Code!=404{t.Fatal("agent not disabled")}
}
func TestAgentCredential(t *testing.T){
 d:=t.TempDir()
 if s,e:=readAgentToken(d);e!=nil||s!=""{t.Fatal(s,e)}
 if e:=initAgentToken(d);e!=nil{t.Fatal(e)}
 s,e:=readAgentToken(d);if e!=nil||len(s)!=64{t.Fatal("invalid generated credential",e)}
 if e=initAgentToken(d);e==nil{t.Fatal("credential overwritten")}
 if e=os.Chmod(filepath.Join(d,"agent-token"),0644);e!=nil{t.Fatal(e)}
 if _,e=readAgentToken(d);e==nil{t.Fatal("accepted public credential file")}
}
func TestAgentSearchBound(t *testing.T){
 a:=&App{agentToken:strings.Repeat("b",64)}
 for i:=0;i<60;i++{a.tracks=append(a.tracks,Track{Title:"Jazz"})}
 r:=httptest.NewRequest("GET","/api/agent/search?q=Jazz&limit=50",nil);r.SetBasicAuth("maos-agent",a.agentToken)
 w:=httptest.NewRecorder();a.agentAPI(w,r)
 var out struct{Tracks []AgentTrack}
 if e:=json.Unmarshal(w.Body.Bytes(),&out);e!=nil||len(out.Tracks)!=50{t.Fatal(w.Code,e,len(out.Tracks))}
}
