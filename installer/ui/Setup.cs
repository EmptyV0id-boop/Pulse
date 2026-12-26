using System;
using System.IO;
using System.Linq;
using System.Threading;
using System.Threading.Tasks;
using System.Diagnostics;
using System.Reflection;
using System.Security.Principal;
using System.Security.Cryptography;
using System.Windows;
using System.Windows.Controls;
using System.Windows.Input;
using System.Windows.Markup;
using System.Windows.Media;
using System.Windows.Media.Animation;
using System.Windows.Media.Imaging;
using System.Windows.Threading;
using Microsoft.Win32;
using Forms=System.Windows.Forms;
[assembly: AssemblyTitle("Pulse Setup")]
[assembly: AssemblyVersion("__PULSE_VERSION__.0")]
class Setup {
 const string Version="__PULSE_VERSION__";
 const string RunKey=@"Software\Microsoft\Windows\CurrentVersion\Run";
 const string Key="PulseGamingDashboard";
 const string PayloadHash="__ENGINE_SHA256__";
 Window w; int stage; string dir,pm="",warning="";
 bool existing,keepPM,upgrade;
 bool motion=SystemParameters.ClientAreaAnimation;
 string exe {get{return Path.Combine(dir,"Pulse.exe");}}
 string tool {get{return Path.Combine(dir,"PresentMon.exe");}}
 string command {get{return "\""+exe+"\" --startup";}}
 T UI<T>(string name) where T:class{return (T)w.FindName(name);}
 Button Btn(string n){return UI<Button>(n);}
 bool Checked(string n){return UI<CheckBox>(n).IsChecked==true;}
 void Say(string n,string msg){UI<TextBlock>(n).Text=msg;}
 void Show(string n,bool visible){UI<UIElement>(n).Visibility=visible?Visibility.Visible:Visibility.Collapsed;}
 static Stream Resource(string name){return Assembly.GetExecutingAssembly().GetManifestResourceStream(name);}
 static string Get(string key,string name){return Registry.GetValue(@"HKEY_CURRENT_USER\"+key,name,"") as string??"";}
 [STAThread] public static int Main(){
  try{
   using(var m=new Mutex(false,@"Local\Pulse.Setup."+WindowsIdentity.GetCurrent().User.Value)){
    try{if(!m.WaitOne(0))return 1;}catch(AbandonedMutexException){}
    var app=new Application();var setup=new Setup();return app.Run(setup.w);
   }
  }catch(Exception ex){
#if TEST
   Console.WriteLine(ex);return 1;
#else
   MessageBox.Show(ex.GetBaseException().Message,"Pulse Setup");return 1;
#endif
  }
 }
 Setup(){
  using(var s=Resource("layout"))w=(Window)XamlReader.Load(s);
  var image=new BitmapImage();
  using(var s=Resource("logo")){image.BeginInit();image.CacheOption=BitmapCacheOption.OnLoad;image.StreamSource=s;image.EndInit();image.Freeze();}
  w.Icon=image;UI<Image>("Logo").Source=UI<Image>("Emblem").Source=image;
  UI<Grid>("Head").MouseLeftButtonDown+=(s,e)=>{if(e.LeftButton==MouseButtonState.Pressed)w.DragMove();};
  Btn("Minimize").Click+=(s,e)=>w.WindowState=WindowState.Minimized;
  Btn("Exit").Click+=(s,e)=>w.Close();
  w.Closing+=(s,e)=>{if(stage==3)e.Cancel=true;};
  Btn("Back").Click+=(s,e)=>Page(stage-1);
  Btn("Next").Click+=async(s,e)=>await Forward();
  w.PreviewKeyDown+=(s,e)=>{if(e.Key==System.Windows.Input.Key.Escape&&stage!=3){if(stage==1||stage==2)Page(stage-1);else w.Close();}};
  dir=Get(@"Software\Microsoft\Windows\CurrentVersion\Uninstall\PulseGamingDashboard_is1","InstallLocation").TrimEnd('\\');
  existing=Path.IsPathRooted(dir)&&File.Exists(exe);
  if(!existing){
   dir=Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData),"Programs","Pulse");
   if(Directory.Exists(dir)&&Directory.EnumerateFileSystemEntries(dir).Any())
    dir=Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData),"Programs","Pulse Dashboard");
  }
  else {
   var v=FileVersionInfo.GetVersionInfo(exe);
   var installed=new System.Version(v.FileMajorPart,v.FileMinorPart,v.FileBuildPart,v.FilePrivatePart);
   var target=new System.Version(Version+".0");
   upgrade=installed<target;
   if(installed>target)throw new Exception("A newer version is installed. Use Check for updates in Pulse.");
  }
  string old=Get(RunKey,Key);
  if(old.Length>0 && !old.EndsWith("\\Pulse.exe\" --startup",StringComparison.OrdinalIgnoreCase)){
   UI<CheckBox>("Startup").Content="Existing startup entry will be preserved";
   UI<CheckBox>("Startup").IsEnabled=false;
  }
  UI<CheckBox>("Startup").IsChecked=old.EndsWith("\\Pulse.exe\" --startup",StringComparison.OrdinalIgnoreCase);
  var desk=UI<CheckBox>("Desktop");
  if(File.Exists(Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.DesktopDirectory),"Pulse.lnk"))){
   desk.IsChecked=true;desk.IsEnabled=false;desk.Content="Keep existing desktop shortcut";
  }
  Btn("Browse").IsEnabled=!existing;
  Btn("Browse").Click+=(s,e)=>{
   using(var f=new Forms.FolderBrowserDialog()){
    f.Description="Select the parent folder for Pulse.";
    if(f.ShowDialog()==Forms.DialogResult.OK){
     dir=Path.GetFileName(f.SelectedPath).Equals("Pulse",StringComparison.OrdinalIgnoreCase)?f.SelectedPath:Path.Combine(f.SelectedPath,"Pulse");
     Location();
    }
   }
  };
  Btn("Capture").Click+=(s,e)=>{
   if(pm!=""){pm="";Location();return;}
   var f=new Microsoft.Win32.OpenFileDialog{Title="Select a trusted PresentMon.exe console build",Filter="Intel PresentMon|PresentMon.exe",CheckFileExists=true};
   if(f.ShowDialog(w)==true&&Path.GetFileName(f.FileName).Equals("PresentMon.exe",StringComparison.OrdinalIgnoreCase)){pm=f.FileName;Location();}
  };
  Location();Page(0);Animate();
#if TEST
  w.ContentRendered+=async(s,e)=>await CheckScreens();
#endif
 }
 void Location(){
  Say("Folder",dir);UI<TextBlock>("Folder").ToolTip=dir;
  Say("LocationHelp",existing?"Existing installation found. Your settings and pairings will stay in place.":"Install for this Windows account. Your settings and pairings stay in place.");
  keepPM=File.Exists(tool);
  Btn("Capture").IsEnabled=!keepPM;Btn("Capture").Content=keepPM?"Detected":pm==""?"Choose file":"Remove";
  Say("CaptureText",keepPM?"Keep existing PresentMon.exe":pm==""?"Optional. Only choose a trusted PresentMon.exe.":pm);
 }
 void Animate(){
  var wave=UI<Canvas>("Waves");
  var paths=new System.Windows.Shapes.Path[29];
  for(int j=0;j<paths.Length;j++){
   var p=paths[j]=new System.Windows.Shapes.Path();
   p.Stroke=new LinearGradientBrush(Color.FromRgb(115,87,248),Color.FromRgb(203,153,255),0);
   p.StrokeThickness=j==14?2:1;p.Opacity=j==14 ? .95:.14+.35*Math.Pow(Math.Sin(j*Math.PI/28),2);
   wave.Children.Add(p);
  }
  double time=0;
  Action draw=()=>{
   for(int j=0;j<paths.Length;j++){
    var g=new StreamGeometry();
    using(var c=g.Open()){
     double k=(j-14)/14.0;
     for(int x=0;x<=740;x+=4){
      double u=(x-370)/370.0;
      double a=0.18+0.82*Math.Exp(-Math.Pow((Math.Abs(u)-.47)*4,2));
      double y=102+a*(39*Math.Sin(u*8+time+k*.9)+17*Math.Sin(14*u-time*.54+k*1.9)+23*k);
      var point=new Point(x,y);
      if(x==0)c.BeginFigure(point,false,false);else c.LineTo(point,true,false);
     }
    }
    g.Freeze();paths[j].Data=g;
   }
  };
  draw();
  if(!motion)return;
  var timer=new DispatcherTimer{Interval=TimeSpan.FromMilliseconds(40)};
  timer.Tick+=(s,e)=>{if((stage==0||stage>=3)&&w.WindowState!=WindowState.Minimized){time+=.029;draw();}};
  timer.Start();
  var scale=new ScaleTransform(1,1);UI<Image>("Emblem").RenderTransform=scale;
  var anim=new DoubleAnimation(1,1.05,TimeSpan.FromSeconds(1.6)){AutoReverse=true,RepeatBehavior=RepeatBehavior.Forever};
  scale.BeginAnimation(ScaleTransform.ScaleXProperty,anim);scale.BeginAnimation(ScaleTransform.ScaleYProperty,anim);
 }
 void Page(int n){
  stage=n;
  Show("Options",n==1);Show("Review",n==2);Show("Intro",n==0||n>=3);Show("Hero",n==0||n>=3);
  Show("Check",n==4);Show("Emblem",n!=4);Show("Launch",n==4);Show("ProgressPanel",n==3);
  Show("Back",n==1||n==2);Show("Next",n!=3);Btn("Exit").IsEnabled=n!=3;
  string verb=upgrade?"Update":existing?"Repair":"Install";
  Btn("Next").Content=new[]{"Get started  →","Continue  →",verb+" Pulse","","Finish"}[n];
  Say("Headline",n==4?"Pulse is ready":n==3?"Installing Pulse":existing?"Welcome back":"Welcome to Pulse");
  Say("Subtitle",n==4?"You can open Pulse anytime from the Start menu.":n==3?"":"Track frame times, temperatures and system performance\nin one live dashboard.");
  Say("ReviewTitle",upgrade?"Ready to update":existing?"Ready to repair":"Ready to install");
  Say("ReviewFolder",dir);
  Say("Summary",(Checked("Desktop")?"Yes":"No")+"\n"+(Checked("Startup")?"System tray":"Off")+"\n"+(keepPM?"Keep PresentMon":pm==""?"Set up later":"Import PresentMon"));
  Say("Notice",n==4?warning:"");
  Say("Caption",new[]{"Pulse "+Version+"   /   Windows x64","Preferences","Review","Installing","Complete"}[n]);
  var row=UI<StackPanel>("Steps");row.Children.Clear();
  for(int i=0;i<5;i++)row.Children.Add(new Border{CornerRadius=new CornerRadius(3),Margin=new Thickness(0,0,5,0),Width=i==n?23:6,Height=6,Background=i<=n?(Brush)w.Resources["Accent"]:new SolidColorBrush(Color.FromRgb(61,59,82))});
  if(motion){
   var panel=UI<Grid>("ContentPanel");var shift=new TranslateTransform();panel.RenderTransform=shift;
   var duration=TimeSpan.FromMilliseconds(240);
   shift.BeginAnimation(TranslateTransform.YProperty,new DoubleAnimation(9,0,duration){EasingFunction=new QuadraticEase{EasingMode=EasingMode.EaseOut}});
   panel.BeginAnimation(UIElement.OpacityProperty,new DoubleAnimation(0,1,duration));
  }
 }
 void Report(int percent,string message){
  w.Dispatcher.Invoke(()=>{UI<ProgressBar>("Progress").Value=percent;Say("ProgressText",message);});
 }
 async Task Forward(){
  if(stage==3)return;
  try{
   if(stage==4){if(Checked("Launch"))Process.Start(new ProcessStartInfo(exe){WorkingDirectory=dir});w.Close();return;}
   if(stage==0){Page(1);return;}
   if(dir.Length>190||dir.StartsWith(@"\\")||dir.IndexOf('"')>=0)throw new Exception("Choose a shorter local folder.");
   if(!existing&&Directory.Exists(dir)&&Directory.EnumerateFileSystemEntries(dir).Any())throw new Exception("Choose an empty Pulse folder to protect the files already there.");
   if(stage==1){Page(2);return;}
   EventWaitHandle active;
   if(EventWaitHandle.TryOpenExisting(@"Local\Pulse.Desktop."+WindowsIdentity.GetCurrent().User.Value,out active)){active.Close();throw new Exception("Quit Pulse from the tray before continuing.");}
   bool desktop=Checked("Desktop"),startup=Checked("Startup");
   Page(3);Report(5,"Checking the installer…");
   await Task.Run(()=>Install(desktop,startup));
   Report(100,"Installation complete");await Task.Delay(320);Page(4);
  }catch(Exception ex){
   if(stage==3)Page(2);
   Say("Notice",ex.GetBaseException().Message);
  }
 }
 void Install(bool desktop,bool startup){
  string temp=Path.Combine(Path.GetTempPath(),"Pulse-"+Guid.NewGuid().ToString("N"));
  Directory.CreateDirectory(temp);
  try{
   string payload=Path.Combine(temp,"Pulse-Setup-x64.exe");
   using(var src=Resource("engine"))using(var f=File.Open(payload,FileMode.CreateNew,FileAccess.Write,FileShare.None))src.CopyTo(f);
   using(var file=File.OpenRead(payload))using(var sha=SHA256.Create()){
    if(BitConverter.ToString(sha.ComputeHash(file)).Replace("-","").ToLowerInvariant()!=PayloadHash)throw new Exception("The setup file failed verification. Download it again.");
    Report(30,"Installing Pulse and Start menu files…");
    string flags="/VERYSILENT /SUPPRESSMSGBOXES /NORESTART /SP- /NOCLOSEAPPLICATIONS /DIR=\""+dir+"\" /TASKS=\""+(desktop?"desktopicon":"!desktopicon")+"\"";
    using(var process=Process.Start(new ProcessStartInfo(payload,flags){UseShellExecute=false,WorkingDirectory=temp})){
     process.WaitForExit();
     if(process.ExitCode!=0||!File.Exists(exe))throw new Exception("Setup could not finish. Check folder access and quit any running copy of Pulse.");
    }
   }

   Report(82,"Saving your preferences…");
   try{
    using(var k=Registry.CurrentUser.CreateSubKey(RunKey)){
     string old=k.GetValue(Key,"") as string;
     if(String.IsNullOrEmpty(old)||String.Equals(old,command,StringComparison.OrdinalIgnoreCase)){
      if(startup){
       using(var prefs=Registry.CurrentUser.CreateSubKey(@"Software\"+Key))prefs.SetValue("RunInBackground",1);
       k.SetValue(Key,command);
      }else k.DeleteValue(Key,false);
     }else warning="Check the existing sign-in entry in Pulse settings.";
    }
   }catch{warning="Check startup preferences in Pulse settings.";}
   if(pm!=""&&!keepPM){
    string incoming=Path.Combine(dir,"PresentMon-"+Guid.NewGuid().ToString("N")+".tmp");
    try{File.Copy(pm,incoming,false);File.Move(incoming,tool);}catch{warning+=" PresentMon could not be imported. Set up FPS capture later.";}
    finally{try{File.Delete(incoming);}catch{}}
   }
  }finally{try{Directory.Delete(temp,true);}catch{}}
 }
#if TEST
 async Task CheckScreens(){
  try{
   string destination=Environment.GetEnvironmentVariable("CAPTURE_DIR");
   Directory.CreateDirectory(destination);
   for(int i=0;i<5;i++){
    if(stage!=i)throw new Exception("Unexpected step "+stage);
    if(i==1&&!existing){
     UI<CheckBox>("Desktop").IsChecked=true;
     UI<CheckBox>("Startup").IsChecked=true;
    }
    await Task.Delay(430);
    Capture(destination,i);
    if(i<2)await Forward();
    else if(i==2){
     var work=Forward();
     await Task.Delay(270);
     if(stage==3)Capture(destination,3);
     await work;
     if(stage!=4||warning!="")throw new Exception("Install failed "+UI<TextBlock>("Notice").Text);
     i=3;
    }
   }
   Application.Current.Shutdown(0);
  }catch(Exception ex){Console.WriteLine(ex);stage=0;Application.Current.Shutdown(1);}
 }
 void Capture(string dest,int n){
  var root=(FrameworkElement)w.Content;root.UpdateLayout();
  var bmp=new RenderTargetBitmap(740,512,96,96,PixelFormats.Pbgra32);bmp.Render(root);
  var enc=new PngBitmapEncoder();enc.Frames.Add(BitmapFrame.Create(bmp));
  using(var f=File.Create(Path.Combine(dest,(n+1)+".png")))enc.Save(f);
 }
#endif
}
