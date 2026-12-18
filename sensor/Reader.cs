using System;
using System.IO;
using System.Globalization;
using System.Reflection;
using System.Diagnostics;
using System.Threading;
using System.Net;
using System.Net.Sockets;
using System.Text;
using LibreHardwareMonitor.Hardware;

[assembly: AssemblyTitle("Pulse CPU sensors")]
[assembly: AssemblyProduct("Pulse")]
[assembly: AssemblyDescription("Local CPU temperature and package power reader")]

internal static class Reader {
    static Assembly Resolve(object sender, ResolveEventArgs args) {
        string id = new AssemblyName(args.Name).Name + ".dll";
        using (Stream input = Assembly.GetExecutingAssembly().GetManifestResourceStream(id)) {
            if (input == null) return null;
            using (MemoryStream bytes = new MemoryStream()) {
                input.CopyTo(bytes);
                return Assembly.Load(bytes.ToArray());
            }
        }
    }

#if SERVICE
    static void Main() {
        AppDomain.CurrentDomain.AssemblyResolve += Resolve;
        System.ServiceProcess.ServiceBase.Run(new PulseService());
    }
#else
    static int Main(string[] args) {
        AppDomain.CurrentDomain.AssemblyResolve += Resolve;
        try {
            if (args.Length == 1 && args[0] == "test") return SelfTest();
            int port;
            if (args.Length != 3 || !Int32.TryParse(args[1], out port) || port < 1024 || port > 65535 ||
                !System.Text.RegularExpressions.Regex.IsMatch(args[2], "^[a-f0-9]{48}$")) return 2;
            if (args[0] == "ask") {
                ProcessStartInfo info = new ProcessStartInfo(Assembly.GetExecutingAssembly().Location,
                    "read " + port.ToString(CultureInfo.InvariantCulture) + " " + args[2]);
                info.UseShellExecute = true;
                info.Verb = "runas";
                using (Process p = Process.Start(info)) { return p == null ? 3 : 0; }
            }
            if (args[0] != "read") return 2;
            using (TcpClient peer = new TcpClient()) {
                peer.Connect(IPAddress.Loopback, port);
                peer.SendTimeout = 3000;
                peer.ReceiveTimeout = 5000;
                using (NetworkStream pipe = peer.GetStream())
                using (StreamWriter writer = new StreamWriter(pipe, new UTF8Encoding(false))) {
                    writer.AutoFlush = true;
                    writer.WriteLine(args[2]);
                    if (pipe.ReadByte() != 1) return 4;
                    try { Measure(pipe, writer); }
                    catch (Exception) { writer.WriteLine("failed");return 5; }
                }
            }
            return 0;
        } catch (Exception) { return 6; }
    }

    static int SelfTest() {
        Computer c = new Computer { IsCpuEnabled = true };
        try {
            c.Open();
            foreach (IHardware h in c.Hardware) {
                h.Update();
                foreach (ISensor s in h.Sensors) { string name = s.Name; }
            }
            return Rank("Core (Tctl/Tdie)") == 4 && Rank("CCD1 (Tdie)") == 0 ? 0 : 7;
        } finally { c.Close(); }
    }

#endif
    static int Rank(string name) {
        string n = name.ToLowerInvariant();
        if (n.Contains("ccd")) return 0;
        if (n.Contains("tctl/tdie")) return 4;
        if (n.Contains("tdie")) return 3;
        if (n.Contains("package")) return 2;
        return n.Contains("tctl") ? 1 : 0;
    }

    internal static string Sample(Computer c) {
        string temp = "", power = "";
        int best = 0;
        foreach (IHardware h in c.Hardware) {
            if (h.HardwareType != HardwareType.Cpu) continue;
            h.Update();
            foreach (ISensor s in h.Sensors) {
                float? value = s.Value;
                if (!value.HasValue) continue;
                float v = value.Value;
                if (s.SensorType == SensorType.Temperature && v > 0 && v < 150 && Rank(s.Name) > best) {
                    best = Rank(s.Name);
                    temp = v.ToString("R", CultureInfo.InvariantCulture);
                }
                if (s.SensorType == SensorType.Power && v > 0 && v < 2000 &&
                    s.Name.IndexOf("package", StringComparison.OrdinalIgnoreCase) >= 0)
                    power = v.ToString("R", CultureInfo.InvariantCulture);
            }
        }
        return "cpu|"+temp+"|"+power;
    }

#if !SERVICE
    static void Measure(NetworkStream pipe, StreamWriter writer) {
        Computer c = new Computer { IsCpuEnabled = true };
        try {
            c.Open();
            do {
                writer.WriteLine(Sample(c));
                Thread.Sleep(1500);
            } while (pipe.ReadByte() == 1);
        } finally { c.Close(); }
    }
#endif
}
