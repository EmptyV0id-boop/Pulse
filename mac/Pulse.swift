import SwiftUI
import Combine

@main struct Pulse: App {
    var body: some Scene {
        Window("Pulse",id:"overview") {
            Dashboard().preferredColorScheme(.dark).tint(accent)
        }
        .defaultSize(width:920,height:740)
        .windowStyle(.hiddenTitleBar)
    }
}

extension View {
    func card(compact: Bool) -> some View {
        self.frame(maxWidth:.infinity,alignment:.leading).padding(compact ? 13 : 20)
            .background(surface,in:RoundedRectangle(cornerRadius:18))
            .overlay(RoundedRectangle(cornerRadius:18).stroke(.white.opacity(0.09)))
    }
}

struct Trend: View {
    let title: String, icon: String, values: [Double], color: Color
    let compact: Bool
    var summary: String {
        guard let peak = values.max() else { return "Waiting for a reading" }
        let average = values.reduce(0, +) / Double(values.count)
        return String(format:"Avg %.0f%%  ·  Peak %.0f%%",average,peak) + "  ·  " + String(values.count) + (values.count == 1 ? " sample" : " samples")
    }
    var body: some View {
        VStack(alignment:.leading,spacing:compact ? 10 : 16) {
            Label(title,systemImage:icon).font(.headline).foregroundStyle(color)
            HStack(spacing:compact ? 10 : 16) {
                Text(values.last.map { String(format:"%.0f%%",$0) } ?? "—")
                    .font(.system(size:38,weight:.bold)).monospacedDigit()
                    .contentTransition(.numericText())
                Canvas { ctx,frame in
                    guard values.count > 1 else { return }
                    var line = Path()
                    for (i,v) in values.enumerated() {
                        let x = frame.width * CGFloat(60-values.count+i)/59
                        let y = 2+(frame.height-4)*(1-CGFloat(v)/100)
                        if i == 0 { line.move(to:CGPoint(x:x,y:y)) }
                        else { line.addLine(to:CGPoint(x:x,y:y)) }
                    }
                    ctx.stroke(line,with:.color(color),style:StrokeStyle(lineWidth:2,lineJoin:.round))
                }.frame(height:compact ? 40 : 68).accessibilityHidden(true)
            }
            Text(summary).monospacedDigit().lineLimit(1).minimumScaleFactor(0.85)
                .foregroundStyle(.secondary).font(.caption)
        }.card(compact:compact)
    }
}

struct Dashboard: View {
    @AppStorage("PulseCompactDashboard") private var compact = false
    @StateObject private var model = Monitor()
    @StateObject private var storage = ScannerModel()
    @State private var showMap = false
    @State private var pending: AppEntry?
    @State private var quitError = false
    @Environment(\.accessibilityReduceMotion) private var reduced
    let timer = Timer.publish(every:1,on:.main,in:.common).autoconnect()
    var state: MonitorState { model.state }
    var body: some View {
        ScrollView {
            VStack(alignment:.leading,spacing:compact ? 10 : 16) {
                HStack {
                    Image(nsImage:NSApplication.shared.applicationIconImage).resizable().frame(width:42,height:42)
                    Text("Pulse").font(.largeTitle.bold())
                    Text(model.chip).lineLimit(1).foregroundStyle(.secondary)
                    Spacer()
                    Circle().fill(model.paused ? amber : mint).frame(width:7,height:7)
                    Text(model.paused ? "Paused" : "Live").foregroundStyle(.secondary)
                    Toggle("Compact view",isOn:$compact).toggleStyle(.button)
                    Button { model.paused.toggle(); model.sample() } label: {
                        Image(systemName:model.paused ? "play.fill" : "pause.fill")
                    }.keyboardShortcut(.space,modifiers:[])
                    .accessibilityLabel(model.paused ? "Resume updates" : "Pause updates")
                    .help("Pause or resume updates (Space)")
                }
                HStack {
                    Label(state.focus,systemImage:"macwindow").lineLimit(1)
                    Spacer()
                    Text("\(ProcessInfo.processInfo.activeProcessorCount) CPU cores")
                    Divider().frame(height:14)
                    Text("Thermal state  ·  "+state.thermal)
                }.foregroundStyle(.secondary).padding(.vertical,4)
                HStack(spacing:compact ? 10 : 16) {
                    Trend(title:"GPU",icon:"square.stack.3d.up",values:state.gpu,color:mint,compact:compact)
                    Trend(title:"CPU",icon:"cpu",values:state.cpu,color:amber,compact:compact)
                }
                memory
                HStack(spacing:compact ? 10 : 16) {
                    stats("Network","network","Download",state.down,"Upload",state.up)
                    stats("Disk activity","internaldrive","Read",state.read,"Write",state.write)
                }
                HStack {
                    Text("Memory usage is estimated. A dash means no reading is available.")
                    Spacer()
                    Link("Releases ↗",destination:URL(string:"https://github.com/EmptyV0id-boop/Pulse/releases")!)
                }.font(.caption).foregroundStyle(.secondary)
            }.padding(compact ? 16 : 26)
        }
        .background(Color(red:0.038,green:0.039,blue:0.057))
        .frame(minWidth:730,minHeight:530)
        .onAppear { model.sample() }.onReceive(timer) { _ in model.sample() }
        .sheet(isPresented:$showMap) { StorageMap(model:storage).preferredColorScheme(.dark) }
        .alert(item:$pending) { item in
            Alert(title:Text("Quit "+item.name+"?"),message:Text("Save any work first. Streaming or recording could stop."),primaryButton:.destructive(Text("Quit")) {
                if !item.app.isTerminated && !item.app.terminate() { quitError = true }
            },secondaryButton:.cancel())
        }
    }
    var memory: some View {
        VStack(alignment:.leading,spacing:compact ? 8 : 12) {
            HStack {
                Label("Unified memory",systemImage:"memorychip").font(.headline)
                Spacer()
                Button {
                    withAnimation(reduced ? nil : .easeInOut(duration:0.24)) { model.expanded.toggle() }
                    model.sample()
                } label: { Label("Top apps",systemImage:model.expanded ? "chevron.up" : "chevron.down") }
            }
            HStack {
                Text(state.ram == 0 ? "—" : size(state.ram)+" / "+size(model.total)).font(.title2.bold())
                Spacer()
                Text(size(state.compressed)+" compressed").foregroundStyle(.secondary)
            }
            ProgressView(value:min(Double(state.ram)/Double(model.total),1)).tint(accent)
            if model.expanded {
                Divider()
                Text("App memory footprint  ·  Main processes only").font(.caption).foregroundStyle(.secondary)
                if state.apps.isEmpty { Text(model.paused ? "Resume to refresh" : "Checking accessible apps…") }
                ForEach(state.apps) { item in
                    HStack {
                        if let icon = item.app.icon { Image(nsImage:icon).resizable().frame(width:20,height:20) }
                        Text(item.name).lineLimit(1)
                        Spacer()
                        Text(size(item.bytes)).monospacedDigit()
                        Button("Quit") { pending = item; quitError = false }
                            .disabled(item.app == NSRunningApplication.current || item.app.bundleIdentifier == "com.apple.finder" || model.paused)
                    }
                }
                if quitError { Text("The app declined the quit request.").foregroundStyle(amber) }
            }
        }.card(compact:compact)
    }
    func stats(_ name:String,_ icon:String,_ a:String,_ x:String,_ b:String,_ y:String) -> some View {
        VStack(alignment:.leading,spacing:compact ? 8 : 14) {
            HStack {
                Label(name,systemImage:icon).font(.headline)
                Spacer()
                if name == "Disk activity" { Button("Storage map") { showMap = true } }
            }.frame(height:24)
            HStack {
                VStack(alignment:.leading) { Text(a).foregroundStyle(.secondary); Text(x).font(.headline) }
                Spacer()
                VStack(alignment:.trailing) { Text(b).foregroundStyle(.secondary); Text(y).font(.headline) }
            }.monospacedDigit()
        }.card(compact:compact)
    }
}
