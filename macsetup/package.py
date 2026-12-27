import io, os, plistlib, struct, subprocess, zipfile
from pathlib import Path

bundle=Path("out/Pulse Setup.app")
contents=bundle/"Contents"
exe=contents/"MacOS/Setup"
res=contents/"Resources"
res.mkdir(exist_ok=True,parents=True)
exe.parent.mkdir(exist_ok=True,parents=True)
env=dict(os.environ, CGO_ENABLED="0",GOOS="darwin",GOARCH="arm64")
subprocess.run(["go","build","-buildvcs=false","-trimpath","-ldflags=-s -w","-o",str(exe),"."],env=env,check=True)
with zipfile.ZipFile("Pulse-Mac-arm64.zip") as src:
    info=plistlib.loads(src.read("Pulse.app/Contents/Info.plist"))
    (res/"Pulse.icns").write_bytes(src.read("Pulse.app/Contents/Resources/Pulse.icns"))
info={k:v for k,v in info.items() if not k.endswith("UsageDescription")}
info.update(CFBundleName="Pulse Setup",CFBundleIdentifier="io.github.emptyv0id-boop.pulse.setup",CFBundleExecutable="Setup")
(contents/"Info.plist").write_bytes(plistlib.dumps(info))
(res/"purego-LICENSE.txt").write_bytes(Path("../macportable/purego-LICENSE").read_bytes())
subprocess.run(["rcodesign","sign",str(bundle)],check=True)
with zipfile.ZipFile("Pulse-Setup-Mac-arm64.zip","w",zipfile.ZIP_DEFLATED) as z:
    for p in sorted(bundle.rglob("*")):
        z.write(p,p.relative_to("out"))

verify=Path("../macportable/verify.py").read_text().replace("Pulse-Mac-arm64.zip","Pulse-Setup-Mac-arm64.zip").replace("Pulse.app/","Pulse Setup.app/").replace("MacOS/Pulse","MacOS/Setup").replace('=="Pulse"','=="Setup"')
exec(verify)
