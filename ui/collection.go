package main
import (
 "encoding/json"
 "errors"
 "io"
 "os"
 "path/filepath"
 "time"
)
const maxHistory=500
const maxFavorites=30000
type HistoryEntry struct { Track AgentTrack; EndedAt string }
type Collection struct { Favorites map[string]bool; History []HistoryEntry }
func emptyCollection()Collection{return Collection{Favorites:map[string]bool{},History:[]HistoryEntry{}}}
func loadCollection(dir string)(Collection,error){
 c:=emptyCollection();f,e:=os.Open(filepath.Join(dir,"collection.json"));if os.IsNotExist(e){return c,nil};if e!=nil{return c,e};defer f.Close()
 b,e:=io.ReadAll(io.LimitReader(f,8<<20+1));if e!=nil{return c,e};if len(b)>8<<20{return c,errors.New("collection exceeds size budget")}
 if e=json.Unmarshal(b,&c);e!=nil{return emptyCollection(),e}
 if len(c.Favorites)>maxFavorites||len(c.History)>maxHistory{return emptyCollection(),errors.New("collection exceeds item budget")}
 if c.Favorites==nil{c.Favorites=map[string]bool{}};if c.History==nil{c.History=[]HistoryEntry{}}
 return c,nil
}
func saveCollection(dir string,c Collection)error{
 b,e:=json.Marshal(c);if e!=nil{return e};if len(b)>8<<20{return errors.New("collection exceeds size budget")}
 f,e:=os.CreateTemp(dir,".collection-");if e!=nil{return e};defer os.Remove(f.Name());defer f.Close()
 if _,e=f.Write(b);e!=nil{return e};if e=f.Sync();e!=nil{return e};if e=f.Close();e!=nil{return e}
 return os.Rename(f.Name(),filepath.Join(dir,"collection.json"))
}
func cloneCollection(c Collection)Collection{
 n:=emptyCollection()
 for k,v:=range c.Favorites{if v{n.Favorites[k]=true}}
 n.History=append(n.History,c.History...);return n
}
// Invoked under App.mu only after the player exits successfully; no writes mid-track.
func (a *App) recordCompleted(t Track){
 if a.collectionError!=""{return}
 n:=cloneCollection(a.collection)
 n.History=append([]HistoryEntry{{agentTrack(t),time.Now().UTC().Format(time.RFC3339)}},n.History...)
 if len(n.History)>maxHistory{n.History=n.History[:maxHistory]}
 if e:=saveCollection(a.dir,n);e!=nil{a.collectionError=e.Error();return}
 a.collection=n
}
