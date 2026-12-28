package main

import (
 "archive/zip"
 "bytes"
 "crypto/sha256"
 "errors"
 "fmt"
 "io"
 "io/fs"
 "os"
 "path/filepath"
 "strings"
)

const payloadHash = "3096cf2824cfc0ba07d8f9cad6209d5beb58b5c37e7342c1243ff7d238ab6ca7"
var occupied = errors.New("Pulse.app already exists")

// The destination must be a new, private staging directory on the target volume.
func unpack(data []byte, dir string) error {
 z,err:=zip.NewReader(bytes.NewReader(data),int64(len(data)))
 if err!=nil{return err}
 for _,f:=range z.File {
  if f.FileInfo().IsDir(){continue}
  if !fs.ValidPath(f.Name)|| !strings.HasPrefix(f.Name,"Pulse.app/") || !f.Mode().IsRegular(){return errors.New("unexpected bundle entry")}
  dest:=filepath.Join(dir,f.Name)
  if err=os.MkdirAll(filepath.Dir(dest),0755);err!=nil{return err}
  if err=extractFile(f,dest);err!=nil{return err}
 }
 exe,err:=os.Stat(filepath.Join(dir,"Pulse.app/Contents/MacOS/Pulse"))
 if err!=nil||exe.Mode()&0111==0{return errors.New("missing Pulse executable")}
 return nil
}

func extractFile(f *zip.File, dest string) error {
 src,err:=f.Open()
 if err!=nil{return err}
 defer src.Close()
 out,err:=os.OpenFile(dest,os.O_WRONLY|os.O_CREATE|os.O_EXCL,f.Mode().Perm()&0755)
 if err!=nil{return err}
 _,err=io.Copy(out,src)
 closeErr:=out.Close()
 if err!=nil{return err}
 return closeErr
}

func install(data []byte, folder string, verify func(string)error, publish func(string,string)error) error {
 if fmt.Sprintf("%x",sha256.Sum256(data))!=payloadHash{return errors.New("invalid download")}
 dest:=filepath.Join(folder,"Pulse.app")
 if _,err:=os.Lstat(dest);err==nil{return occupied}else if !os.IsNotExist(err){return err}
 stage,err:=os.MkdirTemp(folder,".pulse-setup-")
 if err!=nil{return err}
 defer os.RemoveAll(stage)
 if err=unpack(data,stage);err!=nil{return err}
 bundle:=filepath.Join(stage,"Pulse.app")
 if err=verify(bundle);err!=nil{return err}
 return publish(bundle,dest)
}
