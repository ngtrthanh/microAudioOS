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
