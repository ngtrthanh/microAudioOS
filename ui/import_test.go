package main

import (
 "errors"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

func TestImportPath(t *testing.T){
 for _,p:=range []string{"Miles Davis/Kind of Blue/01.flac","Album/CD 1/Track.WAV","Album/cover.jpg","Nghệ sĩ/Album/ghi chú.txt"}{
  if _,e:=importPath(p);e!=nil{t.Fatalf("%q: %v",p,e)}
 }
 for _,p:=range []string{"../x.flac","Album/../x.wav","/etc/x.wav","C:/x.wav","Album\\x.wav","Album//x.wav","Album/.secret.wav","Album/x.sh","Album/x\x00.wav","track.wav"}{
  if _,e:=importPath(p);e==nil{t.Fatalf("unsafe path accepted: %q",p)}
 }
}

func TestImportStore(t *testing.T){
 dir:=t.TempDir()
 root,e:=os.Open(dir);if e!=nil{t.Fatal(e)};defer root.Close()
 parts:=[]string{"Artist","Album","01.flac"}
 if e=storeImport(root,parts,strings.NewReader("abc"),3);e!=nil{t.Fatal(e)}
 p:=filepath.Join(dir,"Artist","Album","01.flac")
 if e=storeImport(root,parts,strings.NewReader("xyz"),3);!errors.Is(e,os.ErrExist){t.Fatalf("duplicate: %v",e)}
 if b,e:=os.ReadFile(p);e!=nil||string(b)!="abc"{t.Fatalf("original changed: %q %v",b,e)}
 for _,tc:=range []struct{name,body string;size int64}{{"short.wav","a",2},{"long.wav","abc",2}}{
  if e=storeImport(root,[]string{"Artist","Album",tc.name},strings.NewReader(tc.body),tc.size);e==nil{t.Fatal("size mismatch accepted")}
  if _,e=os.Stat(filepath.Join(dir,"Artist","Album",tc.name));!os.IsNotExist(e){t.Fatalf("partial published: %v",e)}
 }
 files,e:=os.ReadDir(filepath.Join(dir,"Artist","Album"));if e!=nil||len(files)!=1{t.Fatalf("temporary files not cleaned: %v %v",files,e)}
 outside:=t.TempDir()
 if e=os.Symlink(outside,filepath.Join(dir,"link"));e!=nil{t.Fatal(e)}
 if e=storeImport(root,[]string{"link","escape.wav"},strings.NewReader("x"),1);e==nil{t.Fatal("symlink traversed")}
 if _,e=os.Stat(filepath.Join(outside,"escape.wav"));!os.IsNotExist(e){t.Fatal("write escaped root")}
}
func TestImportRejectOSFilesystem(t *testing.T){
 s,f,e:=storage("/");if f!=nil{f.Close()}
 if e==nil||s.Ready{t.Fatal("OS filesystem accepted")}
}
