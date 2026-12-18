using System;
using System.IO;
using System.IO.MemoryMappedFiles;
using System.Security.AccessControl;
using System.Security.Principal;
using System.ServiceProcess;
using System.Text;
using System.Threading;
using LibreHardwareMonitor.Hardware;

internal sealed class PulseService : ServiceBase {
    readonly ManualResetEvent stop = new ManualResetEvent(false);
    Thread worker;
    MemoryMappedFile channel;
    internal PulseService() {
        ServiceName = "PulseCpuSensors";
        CanShutdown = true;
        AutoLog = false;
    }

    protected override void OnStart(string[] args) {
        var access = new MemoryMappedFileSecurity();
        access.AddAccessRule(new AccessRule<MemoryMappedFileRights>(
            new SecurityIdentifier(WellKnownSidType.LocalSystemSid, null),
            MemoryMappedFileRights.FullControl, AccessControlType.Allow));
        access.AddAccessRule(new AccessRule<MemoryMappedFileRights>(
            new SecurityIdentifier(WellKnownSidType.InteractiveSid, null),
            MemoryMappedFileRights.Read, AccessControlType.Allow));
        access.AddAccessRule(new AccessRule<MemoryMappedFileRights>(
            new SecurityIdentifier(WellKnownSidType.BuiltinAdministratorsSid, null),
            MemoryMappedFileRights.Read, AccessControlType.Allow));
        channel = MemoryMappedFile.CreateNew(@"Global\PulseCpuSensors.v1", 128,
            MemoryMappedFileAccess.ReadWrite, MemoryMappedFileOptions.None, access, HandleInheritability.None);
        stop.Reset();
        worker = new Thread(Loop);
        worker.IsBackground = true;
        worker.Start();
    }

    protected override void OnStop() {
        stop.Set();
        if (worker.Join(6000)) channel.Dispose();
    }
    protected override void OnShutdown() { OnStop(); }

    // Only the service writes. A zero timestamp invalidates a sample during publication.
    static void Publish(MemoryMappedViewAccessor view, string sample) {
        byte[] data = Encoding.ASCII.GetBytes(sample+"\0");
        if (data.Length > 120) return;
        view.Write(0, (long)0);
        Thread.MemoryBarrier();
        view.WriteArray(8, data, 0, data.Length);
        Thread.MemoryBarrier();
        view.Write(0, DateTime.UtcNow.ToFileTimeUtc());
    }
    void Loop() {
        using (var view = channel.CreateViewAccessor(0,128,MemoryMappedFileAccess.ReadWrite)) {
            while (!stop.WaitOne(0)) {
                try { MonitorCPU(view); }
                catch (Exception) { Publish(view, "cpu||"); }
                if (stop.WaitOne(10000)) break;
            }
        }
    }
    void MonitorCPU(MemoryMappedViewAccessor view) {
        var cpu = new Computer { IsCpuEnabled = true };
        try {
            cpu.Open();
            int missed = 0;
            do {
                string sample = Reader.Sample(cpu);
                Publish(view, sample);
                missed = sample == "cpu||" ? missed + 1 : 0;
                if (missed >= 8) break;
            } while (!stop.WaitOne(1500));
        } finally { cpu.Close(); }
    }
}
