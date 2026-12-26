$ErrorActionPreference='Stop'
Invoke-WebRequest -UseBasicParsing 'https://github.com/EmptyV0id-boop/Pulse/releases/download/v1.21.0/Pulse-Setup-x64.exe' -OutFile Setup.exe
if ((Get-FileHash Setup.exe).Hash -ne '8abc694c2446a3c0e2c4aedb912bfcbb9d50885f4a361e6dbb62376a3f16913f') {throw 'Wrong release'}
mkdir screens | Out-Null
Add-Type -ReferencedAssemblies System.Drawing -TypeDefinition @'
using System;
using System.Text;
using System.Runtime.InteropServices;
using System.Drawing;
using System.Drawing.Imaging;
using System.Threading;
using System.Collections.Generic;
public class Wizard {
 delegate bool CB(IntPtr h,IntPtr arg);
 [DllImport("user32")] static extern bool EnumWindows(CB cb,IntPtr p);
 [DllImport("user32")] static extern bool EnumChildWindows(IntPtr win,CB cb,IntPtr p);
 [DllImport("user32")] static extern bool IsWindowVisible(IntPtr h);
 [DllImport("user32")] static extern bool IsWindowEnabled(IntPtr h);
 [DllImport("user32",CharSet=CharSet.Unicode)] static extern int GetClassName(IntPtr h,StringBuilder sb,int size);
 [DllImport("user32",CharSet=CharSet.Unicode)] static extern int GetWindowText(IntPtr h,StringBuilder sb,int size);
 [DllImport("user32",CharSet=CharSet.Unicode)] static extern IntPtr SendMessage(IntPtr h,int msg,int len,StringBuilder sb);
 [DllImport("user32")] static extern bool PostMessage(IntPtr h,int msg,IntPtr w,IntPtr l);
 [DllImport("user32")] static extern bool PrintWindow(IntPtr h,IntPtr dc,int flags);
 [DllImport("user32")] static extern bool GetWindowRect(IntPtr h,out Rect r);
 struct Rect { public int l,t,r,b; }
 static IntPtr win;
 static string Cl(IntPtr h){var b=new StringBuilder(200);GetClassName(h,b,200);return b.ToString();}
 static string Label(IntPtr h){var b=new StringBuilder(500);SendMessage(h,13,500,b);return b.ToString().Replace("&","");}
 static IntPtr Find(string label){
   IntPtr button=IntPtr.Zero;
   EnumChildWindows(win,delegate(IntPtr h,IntPtr p){
     if(IsWindowVisible(h)&&IsWindowEnabled(h)&&Cl(h).Contains("Button")&&Label(h).StartsWith(label))button=h;
     return true;
   },IntPtr.Zero);
   return button;
 }
 static void Shot(string name){
   Rect r;GetWindowRect(win,out r);
   using(var bmp=new Bitmap(r.r-r.l,r.b-r.t,PixelFormat.Format24bppRgb)){
    using(var g=Graphics.FromImage(bmp)){
     var dc=g.GetHdc();PrintWindow(win,dc,2);g.ReleaseHdc(dc);
    }
    bmp.Save("screens/"+name+".png",ImageFormat.Png);
   }
 }
 public static void Run(){
   for(int i=0;i<120 && win==IntPtr.Zero;i++){
    Thread.Sleep(250);
    EnumWindows(delegate(IntPtr h,IntPtr p){
      if(IsWindowVisible(h)&&Cl(h)=="TWizardForm"){
        var sb=new StringBuilder(256);GetWindowText(h,sb,256);
        Console.WriteLine(sb.ToString());
        if(sb.ToString().Contains("Pulse"))win=h;
      }
      return true;
    },IntPtr.Zero);
   }
   if(win==IntPtr.Zero)throw new Exception("No setup window");
   int index=0;
   foreach(var name in new[]{"01-Welcome","02-Shortcuts","03-PresentMon","04-Ready"}){
    Thread.Sleep(900);Shot(name);
    var next=Find(++index==4?"Install":"Next");
    if(next==IntPtr.Zero)throw new Exception("Missing button at "+name);
    PostMessage(next,0xf5,IntPtr.Zero,IntPtr.Zero);
   }
   Thread.Sleep(40);
   for(int i=0;i<15;i++){
    if(Find("Finish")!=IntPtr.Zero)break;
    Shot("05-Progress-"+i.ToString("00"));Thread.Sleep(30);
   }
   for(int i=0;i<120 && Find("Finish")==IntPtr.Zero;i++)Thread.Sleep(200);
   Thread.Sleep(500);Shot("06-Finish");
   if(Find("Finish")==IntPtr.Zero)throw new Exception("Did not finish");
 }
}
'@
Start-Process .\Setup.exe -ArgumentList '/SP-','/NORESTART'
[Wizard]::Run()
Get-ChildItem screens
