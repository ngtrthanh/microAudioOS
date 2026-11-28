package main

import (
 "errors"
 "fmt"
 "io"
 "net/http"
 "os"
 "path/filepath"
 "strings"
 "syscall"
 "time"
 "unicode"
 "unicode/utf8"
)

const uploadMax int64 = 2 << 30
const uploadReserve uint64 = 256 << 20

type ImportStorage struct {
 Root string
 Ready bool
 Free uint64
 Total uint64
 Reserve uint64
 MaxFile int64
 Message string
}

func importPath(raw string)([]string,error){
 if !utf8.ValidString(raw)||len(raw)>2048||strings.ContainsAny(raw,"\\:")||strings.HasPrefix(raw,"/"){return nil,errors.New("invalid relative path")}
 parts:=strings.Split(raw,"/")
 if len(parts)<2||len(parts)>16{return nil,errors.New("select an album folder")}
 for _,s:=range parts{
  if s==""||s=="."||s==".."||strings.HasPrefix(s,".")||len(s)>240||strings.TrimSpace(s)!=s||strings.IndexFunc(s,unicode.IsControl)>=0{return nil,errors.New("unsafe folder or filename")}
 }
 switch strings.ToLower(filepath.Ext(parts[len(parts)-1])){
 case ".flac",".wav",".jpg",".jpeg",".png",".cue",".log",".txt":
 default:return nil,errors.New("unsupported file extension")
 }
 return parts,nil
}

func storage(root string)(ImportStorage,*os.File,error){
 s:=ImportStorage{Root:root,Reserve:uploadReserve,MaxFile:uploadMax}
 real,e:=filepath.EvalSymlinks(root);if e!=nil||real!=root{return s,nil,errors.New("music path must exist without symlink components")}
 fd,e:=syscall.Open(root,syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC,0)
 if e!=nil{return s,nil,e}
 f:=os.NewFile(uintptr(fd),root)
 var a,b syscall.Stat_t
 var fs syscall.Statfs_t
 if e=syscall.Fstat(fd,&a);e==nil{e=syscall.Stat("/",&b)}
 if e==nil{e=syscall.Fstatfs(fd,&fs)}
 if e!=nil{f.Close();return s,nil,e}
 if a.Dev==b.Dev{f.Close();return s,nil,errors.New("mount a separate music data filesystem; OS partition uploads are disabled")}
 s.Total=uint64(fs.Blocks)*uint64(fs.Bsize);s.Free=uint64(fs.Bavail)*uint64(fs.Bsize)
 if fs.Flags&1!=0{f.Close();return s,nil,errors.New("music filesystem is read-only")}
 if s.Free<=uploadReserve{f.Close();return s,nil,errors.New("less than 256 MiB free reserve")}
 s.Ready=true;s.Message="Music storage ready"
 return s,f,nil
}

func openImportDir(root *os.File,parts []string)(*os.File,error){
 var rootStat syscall.Stat_t
 if e:=syscall.Fstat(int(root.Fd()),&rootStat);e!=nil{return nil,e}
 fd,e:=syscall.Dup(int(root.Fd()));if e!=nil{return nil,e};syscall.CloseOnExec(fd)
 for _,name:=range parts{
  next,e:=syscall.Openat(fd,name,syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC,0)
  if e==syscall.ENOENT{
   e=syscall.Mkdirat(fd,name,0755)
   if e==nil||e==syscall.EEXIST{next,e=syscall.Openat(fd,name,syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC,0)}
  }
  syscall.Close(fd)
  if e!=nil{return nil,e}
  var st syscall.Stat_t
  if e=syscall.Fstat(next,&st);e!=nil||st.Dev!=rootStat.Dev{syscall.Close(next);return nil,errors.New("nested mount or invalid directory")}
  fd=next
 }
 return os.NewFile(uintptr(fd),"import-directory"),nil
}

func storeImport(root *os.File,parts []string,body io.Reader,size int64)error{
 parent,e:=openImportDir(root,parts[:len(parts)-1]);if e!=nil{return e};defer parent.Close()
 // The directory descriptor anchors the path even if a directory is renamed.
 base:=fmt.Sprintf("/proc/self/fd/%d",parent.Fd())
 dst:=filepath.Join(base,parts[len(parts)-1])
 if _,e=os.Lstat(dst);e==nil{return os.ErrExist}else if !os.IsNotExist(e){return e}
 tmp,e:=os.CreateTemp(base,".maos-upload-");if e!=nil{return e}
 defer os.Remove(tmp.Name());defer tmp.Close()
 n,e:=io.Copy(tmp,io.LimitReader(body,size+1))
 if e!=nil{return e};if n!=size{return errors.New("upload size mismatch")}
 if e=tmp.Chmod(0644);e!=nil{return e}
 if e=tmp.Sync();e!=nil{return e}
 if e=tmp.Close();e!=nil{return e}
 // Atomic no-overwrite publication. Requires filesystem hard-link support (ext4 recommended).
 if e=os.Link(tmp.Name(),dst);e!=nil{return e}
 if e=os.Remove(tmp.Name());e!=nil{return fmt.Errorf("file saved, temp cleanup failed: %w",e)}
 if e=parent.Sync();e!=nil{return fmt.Errorf("file saved, directory sync failed: %w",e)}
 return nil
}

func (a *App) importAPI(w http.ResponseWriter,r *http.Request){
 if r.URL.Path=="/api/import/storage"&&r.Method=="GET"{
  s,f,e:=storage(a.root);if f!=nil{f.Close()};if e!=nil{s.Message=e.Error()}
  a.mu.Lock();if a.busy||a.probing||a.importing{s.Ready=false;s.Message="Finish playback, probe or current upload first"};a.mu.Unlock()
  reply(w,s);return
 }
 if r.URL.Path!="/api/import/file"||r.Method!="POST"{fail(w,405,"invalid import request");return}
 parts,e:=importPath(r.URL.Query().Get("path"));if e!=nil{fail(w,400,e.Error());return}
 size:=r.ContentLength
 ext:=strings.ToLower(filepath.Ext(parts[len(parts)-1]))
 limit:=uploadMax;if ext!=".flac"&&ext!=".wav"{limit=10<<20}
 if size<=0||size>limit{fail(w,413,"invalid file size or missing Content-Length");return}
 a.mu.Lock()
 if a.busy||a.probing||a.importing{a.mu.Unlock();fail(w,409,"Playback, probe or another upload is active");return}
 a.importing=true;a.mu.Unlock()
 defer func(){a.mu.Lock();a.importing=false;a.mu.Unlock()}()
 s,root,e:=storage(a.root);if e!=nil{fail(w,409,e.Error());return};defer root.Close()
 if uint64(size)>s.Free-s.Reserve{fail(w,507,"insufficient music storage");return}
 ctl:=http.NewResponseController(w)
 if e=ctl.SetReadDeadline(time.Now().Add(20*time.Minute));e!=nil{fail(w,500,"cannot set upload read deadline");return}
 if e=ctl.SetWriteDeadline(time.Now().Add(21*time.Minute));e!=nil{fail(w,500,"cannot set upload write deadline");return}
 r.Body=http.MaxBytesReader(w,r.Body,size)
 if e=storeImport(root,parts,r.Body,size);e!=nil{
  if errors.Is(e,os.ErrExist){w.Header().Set("Content-Type","application/json");w.WriteHeader(409);reply(w,map[string]string{"error":"Destination already exists; no overwrite","code":"exists"});return}
  fail(w,500,e.Error());return
 }
 reply(w,map[string]any{"saved":true,"bytes":size})
}
