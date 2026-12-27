package main
import("os";"testing";"errors";"path/filepath")
func TestSetup(t *testing.T){
 data,e:=os.ReadFile("Pulse-Mac-arm64.zip");if e!=nil{t.Fatal(e)}
 d:=t.TempDir()
 ok:=func(string)error{return nil}
 fail:=func(string)error{return errors.New("verification failed")}
 if install(nil,d,ok,os.Rename)==nil||install(data,d,fail,os.Rename)==nil{t.Fatal("unsafe install")}
 if entries,_:=os.ReadDir(d);len(entries)>0{t.Fatal("left staged data")}
 if e=install(data,d,ok,os.Rename);e!=nil{t.Fatal(e)}
 if !errors.Is(install(data,d,ok,os.Rename),occupied){t.Fatal("overwrite")}
 if _,e=os.Stat(filepath.Join(d,"Pulse.app/Contents/_CodeSignature/CodeResources"));e!=nil{t.Fatal(e)}
}
