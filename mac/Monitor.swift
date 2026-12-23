import SwiftUI
import Metal

let accent = Color(red: 0.68, green: 0.59, blue: 1)
let mint = Color(red: 0.33, green: 0.87, blue: 0.78)
let amber = Color(red: 1, green: 0.68, blue: 0.44)
let surface = Color(red: 0.079, green: 0.083, blue: 0.114)

func size(_ n: UInt64) -> String {
    ByteCountFormatter.string(fromByteCount: Int64(clamping: n), countStyle: .file)
}

func rate(_ now: UInt64, _ old: UInt64, _ seconds: Double) -> String {
    guard seconds > 0, now >= old else { return "—" }
    return size(UInt64(Double(now-old)/seconds)) + "/s"
}

struct AppEntry: Identifiable {
    let app: NSRunningApplication
    let bytes: UInt64
    var id: pid_t { app.processIdentifier }
    var name: String { app.localizedName ?? "Application" }
}

struct MonitorState {
    var cpu: [Double] = [], gpu: [Double] = []
    var ram: UInt64 = 0, compressed: UInt64 = 0
    var down = "—", up = "—", read = "—", write = "—"
    var thermal = "—", focus = "—"
    var apps: [AppEntry] = []
    var old: PulseSample?
    var stamp = 0.0

    mutating func update(_ s: PulseSample, at now: Double) {
        let dt = now - stamp
        defer { old = s; stamp = now }
        ram = s.memory
        compressed = s.compressed
        if dt > 6 { cpu.removeAll(); gpu.removeAll() }
        if s.gpu >= 0 { gpu = Array((gpu + [Double(s.gpu)]).suffix(60)) }
        else { gpu.removeAll() }
        down = "—"; up = "—"; read = "—"; write = "—"
        guard let p = old, dt > 0, dt < 6 else { return }
        if s.busy >= p.busy && s.idle >= p.idle && p.busy+p.idle > 0 {
            let active = s.busy-p.busy, total = active + (s.idle-p.idle)
            if total > 0 { cpu = Array((cpu + [100*Double(active)/Double(total)]).suffix(60)) }
        } else { cpu.removeAll() }
        if p.networkOK == 1 && s.networkOK == 1 {
            down = rate(s.input,p.input,dt); up = rate(s.output,p.output,dt)
        }
        if p.diskOK == 1 && s.diskOK == 1 {
            read = rate(s.readBytes,p.readBytes,dt); write = rate(s.writtenBytes,p.writtenBytes,dt)
        }
    }
}

final class Monitor: ObservableObject {
    @Published var state = MonitorState()
    @Published var paused = false
    @Published var expanded = false
    let chip = MTLCreateSystemDefaultDevice()?.name ?? "Apple silicon"
    let total = ProcessInfo.processInfo.physicalMemory
    private var sampling = false
    private var lastApps = -10.0
    func sample() {
        guard !paused, !sampling else { return }
        sampling = true
        let now = ProcessInfo.processInfo.systemUptime
        let refresh = expanded && now-lastApps >= 3
        let candidates = refresh ? NSWorkspace.shared.runningApplications.filter { $0.activationPolicy == .regular && !$0.isTerminated } : []
        DispatchQueue.global(qos: .utility).async {
            let s = pulseRead()
            let apps = candidates.map { AppEntry(app:$0,bytes:pulseFootprint($0.processIdentifier)) }
                .filter { $0.bytes > 0 }.sorted { $0.bytes > $1.bytes }
            DispatchQueue.main.async {
                self.sampling = false
                guard !self.paused else { return }
                var next = self.state
                next.update(s, at:now)
                if refresh { next.apps = Array(apps.prefix(8)); self.lastApps = now }
                next.focus = NSWorkspace.shared.frontmostApplication?.localizedName ?? "—"
                switch ProcessInfo.processInfo.thermalState {
                case .nominal: next.thermal = "Nominal"
                case .fair: next.thermal = "Fair"
                case .serious: next.thermal = "Serious"
                case .critical: next.thermal = "Critical"
                @unknown default: next.thermal = "—"
                }
                self.state = next
            }
        }
    }
}
