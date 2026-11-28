package main

import (
 "encoding/binary"
 "io"
 "os"
 "strings"
 "unicode/utf8"
)

// Read bounded native FLAC metadata; malformed/unsupported files retain folder metadata.
// No audio decoding, subprocesses, network requests or external dependencies.
func enrichFLAC(t *Track) {
 f,e:=os.Open(t.path);if e!=nil{return};defer f.Close()
 var sig [4]byte
 if _,e=io.ReadFull(f,sig[:]);e!=nil||string(sig[:])!="fLaC"{return}
 budget:=int64(16<<20)
 for i:=0;i<128;i++{
  var h [4]byte
  if _,e=io.ReadFull(f,h[:]);e!=nil{return}
  n:=int64(h[1])<<16|int64(h[2])<<8|int64(h[3])
  budget-=4+n;if budget<0{return}
  switch h[0]&127{
  case 0:
   if n!=34{return}
   b:=make([]byte,34);if _,e=io.ReadFull(f,b);e!=nil{return}
   v:=binary.BigEndian.Uint64(b[10:18])
   t.SampleRate=int(v>>44)
   t.Channels=int((v>>41)&7)+1
   t.Bits=int((v>>36)&31)+1
   samples:=v&((1<<36)-1)
   if t.SampleRate>0{t.Duration=float64(samples)/float64(t.SampleRate)}
  case 4:
   if n>1<<20{return}
   b:=make([]byte,int(n));if _,e=io.ReadFull(f,b);e!=nil{return}
   applyComments(t,b)
  default:
   if _,e=f.Seek(n,io.SeekCurrent);e!=nil{return}
  }
  if h[0]&128!=0{return}
 }
}

func applyComments(t *Track,b []byte){
 readNum:=func()(uint32,bool){if len(b)<4{return 0,false};n:=binary.LittleEndian.Uint32(b[:4]);b=b[4:];return n,true}
 vendor,ok:=readNum();if !ok||uint64(vendor)>uint64(len(b)){return};b=b[int(vendor):]
 count,ok:=readNum();if !ok||count>10000{return}
 tags:=map[string]string{}
 for i:=uint32(0);i<count;i++{
  n,ok:=readNum();if !ok||uint64(n)>uint64(len(b)){return}
  part:=b[:int(n)];b=b[int(n):]
  if len(part)>4096||!utf8.Valid(part){continue}
  k,v,ok:=strings.Cut(string(part),"=");if !ok{continue}
  k=strings.ToUpper(k);v=strings.TrimSpace(v)
  if v!=""&&tags[k]==""{tags[k]=v}
 }
 for k,p:=range map[string]*string{"TITLE":&t.Title,"ARTIST":&t.Artist,"ALBUM":&t.Album,"ALBUMARTIST":&t.AlbumArtist,"GENRE":&t.Genre,"DATE":&t.Date,"TRACKNUMBER":&t.TrackNumber,"DISCNUMBER":&t.DiscNumber,"COMPOSER":&t.Composer}{
  if v:=tags[k];v!=""{*p=v}
 }
}
