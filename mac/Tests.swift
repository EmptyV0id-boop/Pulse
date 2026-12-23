import SwiftUI
@main struct Tests {
    static func main() throws {
        var m = MonitorState(), s = PulseSample()
        s.busy = 100; s.idle = 200; s.gpu = -1
        m.update(s,at:1)
        s.busy += 30; s.idle += 70
        m.update(s,at:2)
        precondition(m.cpu == [30] && m.gpu.isEmpty)
        precondition(rate(1,3,1) == "—")
        let root = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        try FileManager.default.createDirectory(at:root,withIntermediateDirectories:true)
        defer { try? FileManager.default.removeItem(at:root) }
        let folder = root.appendingPathComponent("Games")
        try FileManager.default.createDirectory(at:folder,withIntermediateDirectories:true)
        try Data(count:200).write(to:folder.appendingPathComponent("game"))
        try Data(count:400).write(to:root.appendingPathComponent("test.mov"))
        try FileManager.default.createSymbolicLink(at:root.appendingPathComponent("loop"),withDestinationURL:root)
        let r = scan(root,Progress(totalUnitCount:1)) { _ in }
        precondition(r.files == 2 && r.total == 600 && r.counts[.games] == 200 && r.largest(nil).first?.value == 400)
        let tiles = layout(r.counts,in:CGRect(x:0,y:0,width:600,height:200))
        precondition(tiles.count == 2 && tiles[0].rect.width == 400)
        print("Pulse Mac tests passed")
    }
}
