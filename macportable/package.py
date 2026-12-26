import io, os, plistlib, struct, subprocess, zipfile
from pathlib import Path
from PIL import Image, ImageDraw
bundle=Path("out/Pulse.app")
contents=bundle/"Contents"
exe=contents/"MacOS/Pulse"
res=contents/"Resources"
res.mkdir(exist_ok=True,parents=True)
exe.parent.mkdir(exist_ok=True,parents=True)
env=dict(os.environ, CGO_ENABLED="0",GOOS="darwin",GOARCH="arm64")
subprocess.run(["go","build","-buildvcs=false","-trimpath","-ldflags=-s -w","-o",str(exe),"."],env=env,check=True)
info=plistlib.loads(Path("../mac/build.sh").read_text().split("<<'PLIST'\n")[1].split("\nPLIST")[0].encode())
info.update(CFBundleVersion="10",CFBundleShortVersionString="1.4.0",NSPrincipalClass="NSApplication")
(contents/"Info.plist").write_bytes(plistlib.dumps(info))
(res/"purego-LICENSE.txt").write_bytes(Path("purego-LICENSE").read_bytes()+b"\n\n## QR encoder"+Path("../NOTICES.md").read_bytes().split(b"## QR encoder",1)[1])
def section(tag,data):
    return tag.encode()+struct.pack(">I",len(data)+8)+data
im=Image.new("RGBA",(1024,1024))
draw=ImageDraw.Draw(im)
for y in range(1024):
    t=y/1024
    draw.line((0,y,1024,y),fill=(int(179-122*t),int(112-91*t),int(255-54*t),255))
mask=Image.new("L",im.size)
ImageDraw.Draw(mask).rounded_rectangle((64,64,960,960),radius=205,fill=255)
im.putalpha(mask)
draw.line([(160,535),(315,535),(420,253),(568,768),(685,406),(750,535),(864,535)],fill="white",width=48,joint="curve")
data=b""
for i,tag in enumerate(["icp4","icp5","icp6","ic07","ic08","ic09","ic10"]):
    f=io.BytesIO()
    im.resize((16<<i,)*2,Image.Resampling.LANCZOS).save(f,format="PNG")
    data+=section(tag,f.getvalue())
(res/"Pulse.icns").write_bytes(section("icns",data))
subprocess.run(["rcodesign","sign",str(bundle)],check=True)
with zipfile.ZipFile("Pulse-Mac-arm64.zip","w",zipfile.ZIP_DEFLATED) as z:
    for p in sorted(bundle.rglob("*")):
        z.write(p,p.relative_to("out"))
