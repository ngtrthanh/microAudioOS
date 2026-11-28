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
 a:=&App{dir:t.TempDir(),token:strings.Repeat("x",48),state:Status{Queue:[]Track{}}}
 h:=a.auth(http.HandlerFunc(a.api))
 for _,tc:=range []struct{auth,header bool; body string; want int}{
 {false,false,"{}",401},
 {true,false,"{}",403},
 {true,true,"{\"Target\":\"-bad\",\"Device\":\"hw:0\"}",400},
 {true,true,"{\"Target\":\"root@192.168.1.10\",\"Device\":\"hw:CARD=DAC,DEV=0\"}",200},
 }{
  r:=httptest.NewRequest("POST","/api/config",strings.NewReader(tc.body));if tc.auth{r.SetBasicAuth("maos",a.token)};if tc.header{r.Header.Set("X-MAOS","1")}
  w:=httptest.NewRecorder();h.ServeHTTP(w,r);if w.Code!=tc.want{t.Fatalf("status %d want %d",w.Code,tc.want)}
 }
 if a.cfg.Target!="root@192.168.1.10"{t.Fatal("config not persisted")}
}
