package main
import (
 "os"
 "path/filepath"
 "testing"
)
func TestCollectionPersistence(t *testing.T){
 dir:=t.TempDir()
 c,e:=loadCollection(dir);if e!=nil{t.Fatal(e)}
 c.Favorites["x"]=true
 if e=saveCollection(dir,c);e!=nil{t.Fatal(e)}
 a:=&App{dir:dir,collection:c}
 a.recordCompleted(Track{ID:"x",Title:"test",path:"/private"})
 got,e:=loadCollection(dir)
 if e!=nil||!got.Favorites["x"]||len(got.History)!=1||got.History[0].Track.ID!="x"{t.Fatalf("%+v %v",got,e)}
 if e=os.WriteFile(filepath.Join(dir,"collection.json"),[]byte("bad"),0600);e!=nil{t.Fatal(e)}
 if _,e=loadCollection(dir);e==nil{t.Fatal("corrupt state accepted")}
}
func TestCollectionCap(t *testing.T){
 a:=&App{dir:t.TempDir(),collection:emptyCollection()}
 for i:=0;i<maxHistory;i++{a.collection.History=append(a.collection.History,HistoryEntry{})}
 a.recordCompleted(Track{ID:"last"})
 if len(a.collection.History)!=maxHistory||a.collection.History[0].Track.ID!="last"{t.Fatal("history cap")}
}
