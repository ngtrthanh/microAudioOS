package main

import (
 "bytes"
 "encoding/binary"
 "os"
 "path/filepath"
 "testing"
)
func TestFLACMetadata(t *testing.T){
 var b bytes.Buffer
 b.WriteString("fLaC")
 b.Write([]byte{0,0,0,34})
 stream:=make([]byte,34)
 binary.BigEndian.PutUint64(stream[10:18],uint64(96000)<<44|uint64(1)<<41|uint64(23)<<36|960000)
 b.Write(stream)
 var comments bytes.Buffer
 put:=func(n uint32){if e:=binary.Write(&comments,binary.LittleEndian,n);e!=nil{t.Fatal(e)}}
 put(0);put(3)
 for _,s:=range []string{"TITLE=Test track","ALBUMARTIST=Test artist","GENRE=Jazz"}{put(uint32(len(s)));comments.WriteString(s)}
 n:=comments.Len();b.Write([]byte{132,byte(n>>16),byte(n>>8),byte(n)});b.Write(comments.Bytes())
 p:=filepath.Join(t.TempDir(),"test.flac")
 if e:=os.WriteFile(p,b.Bytes(),0600);e!=nil{t.Fatal(e)}
 track:=Track{path:p};enrichFLAC(&track)
 if track.SampleRate!=96000||track.Bits!=24||track.Channels!=2||track.Duration!=10||track.Title!="Test track"||track.AlbumArtist!="Test artist"||track.Genre!="Jazz"{t.Fatalf("unexpected metadata: %+v",track)}
}
func TestTruncatedComments(t *testing.T){v:=Track{Title:"fallback"};applyComments(&v,[]byte{255,255,255,255});if v.Title!="fallback"{t.Fatal(v.Title)}}
