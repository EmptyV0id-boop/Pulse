package main

import (
 _ "embed"
 "errors"
 "os"
 "os/exec"
 "path/filepath"
 "runtime"
 "github.com/ebitengine/purego"
 "github.com/ebitengine/purego/objc"
)

//go:embed setup.html
var html string
//go:embed Pulse-Mac-arm64.zip
var payload []byte

type id = objc.ID
type rect struct{ X, Y, W, H float64 }

var sel = objc.RegisterName

func class(s string) id                        { return id(objc.GetClass(s)) }
func send(o id, method string, args ...any) id { return o.Send(sel(method), args...) }
func str(s string) id                          { return send(class("NSString"), "stringWithUTF8String:", s) }
func text(o id) string {
	if o == 0 {
		return ""
	}
	return objc.Send[string](o, sel("UTF8String"))
}
func makeObj(name string) id { return send(class(name), "new") }
func load(name string) uintptr {
	lib, err := purego.Dlopen("/System/Library/Frameworks/"+name+".framework/"+name, purego.RTLD_GLOBAL|purego.RTLD_LAZY)
	if err != nil {
		panic(err)
	}
	return lib
}

var app, view, window id

var installed, existing string
var renameExclusive func(string,string,uint32) int32

func publish(src,dst string)error{
 // Darwin RENAME_EXCL refuses to replace a file that appeared while staging.
 if renameExclusive(src,dst,4)!=0{return errors.New("destination unavailable")}
 return nil
}
func verify(path string) error {
 return exec.Command("/usr/bin/codesign","--verify","--strict",path).Run()
}
func state(name string){
 send(view,"evaluateJavaScript:completionHandler:",str("render('"+name+"')"),id(0))
}
func message(_ id,_ objc.SEL,_ id,msg id){
 if send(send(msg,"frameInfo"),"isMainFrame")==0{return}
 cmd:=text(send(msg,"body"))
 switch cmd{
 case "quit":send(app,"terminate:",id(0))
 case "showExisting":
  if existing!=""{exec.Command("/usr/bin/open","-R",existing).Run()}
 case "open","reveal":
  if installed==""{return}
  if cmd=="reveal"{exec.Command("/usr/bin/open","-R",installed).Run();return}
  if exec.Command("/usr/bin/open",installed).Run()!=nil{state("openError");return}
  send(app,"terminate:",id(0))
 case "all","mine":
  if installed!=""{return}
  existing=""
  folder:="/Applications"
  if cmd=="mine"{
   home,e:=os.UserHomeDir()
   if e!=nil{state("error");return}
   folder=filepath.Join(home,"Applications")
   if os.MkdirAll(folder,0755)!=nil{state("error");return}
  }
  err:=install(payload,folder,verify,publish)
  if errors.Is(err,occupied){existing=filepath.Join(folder,"Pulse.app");state("exists");return}
  if errors.Is(err,os.ErrPermission){state("permission");return}
  if err!=nil{state("error");return}
  installed=filepath.Join(folder,"Pulse.app")
  state("done")
 }
}

func init() { runtime.LockOSThread() }
func main() {
	load("Cocoa")
	load("WebKit")

 purego.RegisterLibFunc(&renameExclusive,purego.RTLD_DEFAULT,"renamex_np")
pool := makeObj("NSAutoreleasePool")
	app = send(class("NSApplication"), "sharedApplication")
	send(app, "setActivationPolicy:", 0)
	bridge, err := objc.RegisterClass("PulseSetupBridge", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{Cmd: sel("userContentController:didReceiveScriptMessage:"), Fn: message},
		
 {Cmd:sel("windowWillClose:"),Fn:func(_ id,_ objc.SEL,_ id){send(app,"terminate:",id(0))}},
 })
	if err != nil {
		panic(err)
	}
	handler := send(id(bridge), "new")
	menu := makeObj("NSMenu")
	item := makeObj("NSMenuItem")
	sub := makeObj("NSMenu")
	send(menu, "addItem:", item)
	send(item, "setSubmenu:", sub)
	send(sub, "addItemWithTitle:action:keyEquivalent:", str("Hide Pulse Setup"), sel("hide:"), str("h"))
	send(sub, "addItemWithTitle:action:keyEquivalent:", str("Quit Pulse Setup"), sel("terminate:"), str("q"))
	send(app, "setMainMenu:", menu)
	// Let the window background extend behind the native traffic lights.
	const fullSizeContentView = 1 << 15
	frame := rect{0, 0, 680, 460}
	window = send(send(class("NSWindow"), "alloc"), "initWithContentRect:styleMask:backing:defer:", frame, 7|fullSizeContentView, 2, false)
	send(window, "setTitle:", str("Pulse Setup"))
	send(window, "setTitleVisibility:", 1) // Keep the window name for Mission Control.
	send(window, "setTitlebarAppearsTransparent:", true)
	send(window, "setTitlebarSeparatorStyle:", 1) // NSTitlebarSeparatorStyleNone
	surfaceColor := send(class("NSColor"), "colorWithSRGBRed:green:blue:alpha:", 9.0/255, 10.0/255, 15.0/255, 1.0)
	send(window, "setBackgroundColor:", surfaceColor)
	send(window, "setDelegate:", handler)

send(window, "setReleasedWhenClosed:", false)
	send(window, "setAppearance:", send(class("NSAppearance"), "appearanceNamed:", str("NSAppearanceNameDarkAqua")))
	config := makeObj("WKWebViewConfiguration")
	send(send(config, "userContentController"), "addScriptMessageHandler:name:", handler, str("pulse"))
	view = send(send(class("WKWebView"), "alloc"), "initWithFrame:configuration:", frame, config)
	send(view, "setUnderPageBackgroundColor:", surfaceColor)
	// Keep WebKit below the draggable title area even while scrolling. AppKit
	// updates the guide when the window is resized or enters full screen.
	root := send(window, "contentView")
	guide := send(window, "contentLayoutGuide")
	send(view, "setTranslatesAutoresizingMaskIntoConstraints:", false)
	send(root, "addSubview:", view)
	const (
		left, right, top, bottom = 1, 2, 3, 4
	)
	for _, edge := range []int{left, right, top, bottom} {
		constraint := send(class("NSLayoutConstraint"), "constraintWithItem:attribute:relatedBy:toItem:attribute:multiplier:constant:", view, edge, 0, guide, edge, 1.0, 0.0)
		send(constraint, "setActive:", true)
	}
	send(view, "loadHTMLString:baseURL:", str(html), id(0))
	send(window, "center")
	
 send(window,"makeKeyAndOrderFront:",id(0))
 send(app,"activateIgnoringOtherApps:",true)
 send(pool,"drain")
 send(app,"run")
}
