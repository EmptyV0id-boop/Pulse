using DmgPack
root = mktempdir()
cp("Pulse.app", joinpath(root,"Pulse.app"))
layout = VolumeLayout(; background="backdrop.png", window_size=(660,420),
    app_position=(160,188), applications_position=(500,188), iconSize=108, textSize=14,
    ShowSidebar=false, ContainerShowSidebar=false, ShowToolbar=false,
    ShowStatusBar=false, ShowPathbar=false, ShowTabView=false,
    backgroundColorRed=8/255, backgroundColorGreen=7/255, backgroundColorBlue=14/255,
    icon="Pulse.app/Contents/Resources/Pulse.icns")
DmgPack.stage(layout,root; volume_name="Pulse Installer")
image = "Pulse-Installer-arm64.dmg"
DmgPack.pack(root,image; volume_name="Pulse Installer")
check = mktempdir()
DmgPack.unpack(image,check)
@assert readlink(joinpath(check,"Applications")) == "/Applications"
@assert read(joinpath(check,".DS_Store")) == read(joinpath(root,".DS_Store"))
@assert any(f -> read(joinpath(check,".background",f)) == read("backdrop.png"), readdir(joinpath(check,".background")))
app = joinpath(check,"Pulse.app")
run(`diff -r Pulse.app $app`)
@assert stat(joinpath(app,"Contents/MacOS/Pulse")).mode & 0o111 != 0

cp(joinpath(check,".DS_Store"), "finder-layout.bin")
cp(only(readdir(joinpath(check,".background"); join=true)), "packed.png")
