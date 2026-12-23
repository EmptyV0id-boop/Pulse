import SwiftUI

struct StorageMap: View {
    @ObservedObject var model: ScannerModel
    @Environment(\.dismiss) var dismiss
    @Environment(\.accessibilityReduceMotion) var reduced
    @State private var selected: Kind?
    var report: Report { model.report }
    func toggle(_ kind: Kind) { selected = selected == kind ? nil : kind }

    var body: some View {
        VStack(alignment:.leading,spacing:14) {
            HStack {
                Label("Storage map",systemImage:"square.grid.2x2").font(.title2.bold())
                Spacer()
                if model.running {
                    ProgressView().controlSize(.small)
                    Button("Stop") { model.cancel() }
                } else {
                    Button("Choose folder…") { selected = nil; model.choose() }.buttonStyle(.borderedProminent)
                }
                Button("Done") { dismiss() }.keyboardShortcut(.cancelAction)
            }
            if let root = model.root {
                Text(root.path).lineLimit(1).truncationMode(.middle).textSelection(.enabled)
                HStack {
                    Text(model.running ? "Scanning…" : model.stopped ? "Partial results" : "Scan complete")
                        .foregroundStyle(accent)
                    Spacer()
                    Text("\(report.files.formatted()) files  ·  \(size(report.total))  ·  \(report.skipped) skipped")
                }.monospacedDigit()
            }
            if report.total > 0 {
                GeometryReader { proxy in
                    let tiles = layout(report.counts,in:CGRect(origin:.zero,size:proxy.size))
                    ZStack(alignment:.topLeading) {
                        ForEach(tiles) { tile in
                            block(tile).transition(.opacity.combined(with:.scale(scale:0.9)))
                        }
                    }
                    .frame(width:proxy.size.width,height:proxy.size.height,alignment:.topLeading)
                    .animation(reduced ? nil : .easeInOut(duration:0.42),value:report.counts)
                }.frame(height:205)
                LazyVGrid(columns:[GridItem(.adaptive(minimum:145),alignment:.leading)],alignment:.leading,spacing:10) {
                    ForEach(Kind.allCases.filter { report.counts[$0] != nil }) { kind in
                        Button { toggle(kind) } label: {
                            HStack(spacing:5) {
                                Circle().fill(kind.color).frame(width:8,height:8)
                                Text(kind.rawValue)
                                Text(size(report.counts[kind] ?? 0)).foregroundStyle(.secondary)
                            }.font(.caption)
                        }.buttonStyle(.plain)
                    }
                }
                HStack {
                    Text(selected.map { $0.rawValue+" · largest folders" } ?? "Largest folders").font(.headline)
                    Spacer()
                    Button("All categories") { selected = nil }.disabled(selected == nil)
                }
                let rows = report.largest(selected)
                ScrollView {
                    VStack(spacing:10) {
                        ForEach(rows.indices,id:\.self) { i in
                            let row = rows[i]
                            Button {
                                NSWorkspace.shared.activateFileViewerSelecting([row.key])
                            } label: {
                                HStack {
                                    Image(systemName:"folder").foregroundStyle(accent)
                                    Text(row.key.path).lineLimit(1).truncationMode(.middle)
                                    Spacer()
                                    Text(size(row.value)).bold()
                                }.contentShape(Rectangle())
                            }.buttonStyle(.plain).help("Reveal in Finder")
                        }
                    }
                }
            } else {
                Spacer()
                VStack(spacing:14) {
                    Image(systemName:"folder.badge.gearshape").font(.system(size:42)).foregroundStyle(accent)
                    Text(model.running ? "Reading file sizes…" : model.root == nil ? "Choose a folder to see what takes up space" : "No readable files with data found")
                        .font(.headline)
                }.frame(maxWidth:.infinity)
                Spacer()
            }
            Text("Logical file sizes only. Folder totals exclude subfolders. Select a row to reveal it in Finder.")
                .font(.caption).foregroundStyle(.secondary)
        }.padding(24).frame(width:710,height:610).background(surface).tint(accent)
    }

    func block(_ tile: Bucket) -> some View {
        let r = tile.rect
        return Button { toggle(tile.id) } label: {
            RoundedRectangle(cornerRadius:9).fill(tile.id.color)
                .overlay(alignment:.leading) {
                    if r.width > 98 && r.height > 50 {
                        VStack(alignment:.leading) {
                            Text(tile.id.rawValue).bold()
                            Text(size(tile.bytes)).font(.caption)
                        }.foregroundStyle(.black).padding(.leading,12)
                    }
                }
                .overlay(RoundedRectangle(cornerRadius:9).stroke(.white.opacity(selected == tile.id ? 1 : 0),lineWidth:2))
        }.buttonStyle(.plain).frame(width:max(0,r.width-4),height:max(0,r.height-4))
         .clipped().position(x:r.midX,y:r.midY).help(tile.id.rawValue+" · "+size(tile.bytes))
         .accessibilityLabel(tile.id.rawValue+" "+size(tile.bytes))
    }
}
