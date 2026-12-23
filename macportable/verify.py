"""Check the distributed ad hoc Apple silicon bundle, including sealed resources."""
import hashlib, struct, zipfile, plistlib
def digest(data):
    return hashlib.sha256(data).digest()

with zipfile.ZipFile("Pulse-Mac-arm64.zip") as archive:
    def read(path):
        return archive.read("Pulse.app/Contents/"+path)
    assert archive.testzip() is None
    info=read("Info.plist")
    metadata=plistlib.loads(info)
    assert metadata["CFBundleExecutable"]=="Pulse"
    assert archive.getinfo("Pulse.app/Contents/MacOS/Pulse").external_attr >> 16 & 0o111 == 0o111
    exe=read("MacOS/Pulse")
    assert struct.unpack_from("<II",exe)==(0xfeedfacf,0x100000c)
    p=32
    for _ in range(struct.unpack_from("<I",exe,16)[0]):
        cmd,length=struct.unpack_from("<II",exe,p)
        if cmd==0x1d:
            offset,total=struct.unpack_from("<II",exe,p+8)
            break
        p+=length
    else:
        raise ValueError("No embedded signature")
    sig=exe[offset:offset+total]
    magic,n,count=struct.unpack_from(">III",sig)
    assert magic==0xfade0cc0 and n<=len(sig)
    blobs={}
    for i in range(count):
        tag,start=struct.unpack_from(">II",sig,12+8*i)
        length=struct.unpack_from(">I",sig,start+4)[0]
        blobs[tag]=sig[start:start+length]
    cd=blobs[0]
    magic,_,_,flags,h,name,slots,pages,limit,width,kind,_,power=struct.unpack_from(">9I4B",cd)
    assert magic==0xfade0c02 and flags&2 and width==32 and kind==2 and limit==offset
    assert cd[name:].split(b'\0')[0].decode()==metadata['CFBundleIdentifier']
    chunk=1<<power
    assert pages==(limit+chunk-1)//chunk
    for i in range(pages):
        assert digest(exe[i*chunk:min(limit,(i+1)*chunk)])==cd[h+i*width:h+(i+1)*width]
    resources=read("_CodeSignature/CodeResources")
    for i,blob in enumerate((info,blobs[2],resources),1):
        assert digest(blob)==cd[h-i*width:h-(i-1)*width]
    entries=plistlib.loads(resources)['files2']
    assert 'Resources/Pulse.icns' in entries
    for path,entry in entries.items():
        assert digest(read(path))==entry['hash2']
    print("Verified arm64 executable permissions,",pages,"code pages, app metadata and",len(entries),"resources")
