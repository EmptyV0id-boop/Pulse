using System;
using System.Diagnostics;
using System.IO;
using System.Reflection;
using System.Security.Principal;
using System.ServiceProcess;
using System.Threading;
using Microsoft.Win32;

[assembly: AssemblyTitle("Pulse CPU sensor service setup")]
[assembly: AssemblyProduct("Pulse")]
[assembly: AssemblyDescription("Install or remove the Pulse CPU sensor service")]

internal static class Setup {
    const string Name = "PulseCpuSensors";
    static readonly string Folder = Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.ProgramFiles), "Pulse CPU Sensors");
    static readonly string Binary = Path.Combine(Folder, "PulseCpuSensors.exe");
    static readonly string Image = "\"" + Binary + "\"";
    static readonly TimeSpan Limit = TimeSpan.FromSeconds(20);

    static int Main(string[] args) {
        if (args.Length != 1) return 2;
        string op = args[0];
        try {
            if (op == "prompt-install" || op == "prompt-remove") {
                var info = new ProcessStartInfo(Assembly.GetExecutingAssembly().Location, op.Substring(7));
                info.UseShellExecute = true;
                info.Verb = "runas";
                info.WorkingDirectory = Environment.SystemDirectory;
                using (Process p = Process.Start(info)) {
                    if (p == null) return 3;
                    p.WaitForExit();
                    return p.ExitCode;
                }
            }
            if (!new WindowsPrincipal(WindowsIdentity.GetCurrent()).IsInRole(WindowsBuiltInRole.Administrator)) return 4;
            if (op == "install") return Install();
            if (op == "remove") return Remove();
            return 2;
        } catch (System.ComponentModel.Win32Exception ex) {
            return ex.NativeErrorCode == 1223 ? 3 : 5;
        } catch (Exception ex) { Console.Error.WriteLine(ex.Message); return 5; }
    }

    // All paths, names and configuration are fixed. Only install the embedded image.
    static void Configure(string args) {
        var info = new ProcessStartInfo(Path.Combine(Environment.SystemDirectory, "sc.exe"), args);
        info.UseShellExecute = false;
        info.CreateNoWindow = true;
        info.WorkingDirectory = Environment.SystemDirectory;
        using (var p = Process.Start(info)) {
            p.WaitForExit();
            if (p.ExitCode != 0) throw new IOException("Service configuration failed");
        }
    }
    static string RegisteredImage() {
        return Registry.GetValue(@"HKEY_LOCAL_MACHINE\SYSTEM\CurrentControlSet\Services\" + Name, "ImagePath", null) as string;
    }
    static int Install() {
        if (RegisteredImage()!=null || Directory.Exists(Folder) || File.Exists(Folder)) return 6;
        Directory.CreateDirectory(Folder);
        bool registered = false;
        try {
            if ((File.GetAttributes(Folder) & FileAttributes.ReparsePoint)!=0) return 6;
            using (Stream source = Assembly.GetExecutingAssembly().GetManifestResourceStream("PulseCpuSensors.exe"))
            using (Stream output = new FileStream(Binary,FileMode.CreateNew,FileAccess.Write,FileShare.None))
                source.CopyTo(output);
            Configure("create " + Name + " binPath= \"\\\"" + Binary + "\\\"\" start= auto DisplayName= \"Pulse CPU Sensors\"");
            registered = true;
            if (!String.Equals(RegisteredImage(),Image,StringComparison.OrdinalIgnoreCase)) throw new IOException();
            Configure("description " + Name + " \"Provides CPU temperature and package power to Pulse through read-only local memory.\"");
            Configure("privs " + Name + " SeChangeNotifyPrivilege/SeCreateGlobalPrivilege");
            using (var s = new ServiceController(Name)) {
                s.Start();
                s.WaitForStatus(ServiceControllerStatus.Running, Limit);
            }
            return 0;
        } catch (Exception ex) {
            Console.Error.WriteLine(ex.Message);
            if (registered) Remove();
            else Cleanup();
            return 7;
        }
    }
    static int Remove() {
        if (!String.Equals(RegisteredImage(),Image,StringComparison.OrdinalIgnoreCase)) return 6;
        if (Directory.Exists(Folder) && (File.GetAttributes(Folder)&FileAttributes.ReparsePoint)!=0) return 6;
        using (var s = new ServiceController(Name)) {
            if (s.Status != ServiceControllerStatus.Stopped) {
                if (s.Status != ServiceControllerStatus.StopPending) s.Stop();
                s.WaitForStatus(ServiceControllerStatus.Stopped, Limit);
            }
        }
        Configure("delete " + Name);
        Cleanup();
        return 0;
    }
    static void Cleanup() {
        for (int i=0;i<30;i++) {
            try {
                File.Delete(Binary);
                if (Directory.Exists(Folder)) Directory.Delete(Folder,false);
                return;
            } catch (IOException) { Thread.Sleep(200); }
              catch (UnauthorizedAccessException) { Thread.Sleep(200); }
        }
        throw new IOException("Could not clean up service files");
    }
}
