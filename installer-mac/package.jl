using DmgPack
root = mktempdir()
cp("Pulse.app", joinpath(root,"Pulse.app"))
layout = VolumeLayout(; background="background.tiff", window_size=(660,420),
    app_position=(160,220), applications_position=(500,220), iconSize=108, textSize=14,
    icon="Pulse.app/Contents/Resources/Pulse.icns")
DmgPack.stage(layout,root; volume_name="Pulse")
image = "Pulse-Mac-arm64.dmg"
DmgPack.pack(root,image; volume_name="Pulse")
check = mktempdir()
DmgPack.unpack(image,check)
@assert readlink(joinpath(check,"Applications")) == "/Applications"
@assert read(joinpath(check,".DS_Store")) == read(joinpath(root,".DS_Store"))
@assert any(f -> read(joinpath(check,".background",f)) == read("background.tiff"), readdir(joinpath(check,".background")))
app = joinpath(check,"Pulse.app")
run(`diff -r Pulse.app $app`)
@assert stat(joinpath(app,"Contents/MacOS/Pulse")).mode & 0o111 != 0
