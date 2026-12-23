import SwiftUI

enum Kind: String, CaseIterable, Identifiable {
    case video = "Video", games = "Games", apps = "Apps", images = "Images", music = "Audio", docs = "Documents", archives = "Archives", other = "Other"
    var id: String { rawValue }
    var color: Color {
        switch self {
        case .video: return mint
        case .games: return accent
        case .apps: return amber
        case .images: return .pink
        case .music: return .cyan
        case .docs: return .yellow
        case .archives: return .indigo
        case .other: return .gray
        }
    }
    static func classify(_ url: URL) -> Kind {
        let path = url.path.lowercased()
        if path.contains("/steamapps/") || path.contains("/games/") || path.contains("/minecraft/") { return .games }
        if path.contains(".app/") { return .apps }
        switch url.pathExtension.lowercased() {
        case "mov","mp4","m4v","mkv","avi","webm","mts": return .video
        case "jpeg","jpg","heic","png","raw","dng","webp","gif","psd","tiff": return .images
        case "wav","mp3","m4a","aac","aiff","flac": return .music
        case "pdf","docx","xlsx","txt","pages","key","numbers","pptx","md": return .docs
        case "zip","dmg","tar","gz","7z","rar","pkg": return .archives
        default: return .other
        }
    }
}

struct Bucket: Identifiable {
    let id: Kind
    let bytes: UInt64
    let rect: CGRect
}

func layout(_ counts: [Kind:UInt64], in bounds: CGRect) -> [Bucket] {
    let items = counts.filter { $0.value > 0 }.sorted {
        $0.value == $1.value ? $0.key.rawValue < $1.key.rawValue : $0.value > $1.value
    }
    func split(_ start: Int, _ end: Int, _ rect: CGRect) -> [Bucket] {
        if start == end { return [] }
        if end == start+1 { return [Bucket(id:items[start].key,bytes:items[start].value,rect:rect)] }
        let total = items[start..<end].reduce(0.0) { $0 + Double($1.value) }
        var i = start+1, sum = Double(items[start].value)
        while i < end-1 && 2*sum+Double(items[i].value)<total {
            sum += Double(items[i].value); i += 1
        }
        let wide = rect.width >= rect.height
        let pair = rect.divided(atDistance:(wide ? rect.width : rect.height)*CGFloat(sum/total), from:wide ? .minXEdge : .minYEdge)
        return split(start,i,pair.slice) + split(i,end,pair.remainder)
    }
    return split(0,items.count,bounds)
}

struct Report {
    var counts: [Kind:UInt64] = [:]
    var folders: [Kind:[URL:UInt64]] = [:]
    var files = 0, skipped = 0
    var total: UInt64 { counts.values.reduce(0,+) }
    mutating func add(_ url: URL, _ bytes: UInt64) {
        let kind = Kind.classify(url)
        counts[kind,default:0] += bytes
        folders[kind,default:[:]][url.deletingLastPathComponent(),default:0] += bytes
        files += 1
    }
    func largest(_ selected: Kind?) -> [(key: URL,value: UInt64)] {
        var sizes: [URL:UInt64] = [:]
        for (k,group) in folders where selected == nil || selected == k {
            for (url,n) in group { sizes[url,default:0] += n }
        }
        return Array(sizes.sorted { $0.value > $1.value }.prefix(8))
    }
}

func scan(_ root: URL, _ progress: Progress, publish: (Report)->Void) -> Report {
    let keys: Set<URLResourceKey> = [.isRegularFileKey,.isSymbolicLinkKey,.fileSizeKey,.isUbiquitousItemKey,.ubiquitousItemDownloadingStatusKey]
    var report = Report(), failures = 0
    guard let files = FileManager.default.enumerator(at:root,includingPropertiesForKeys:Array(keys),options:[],errorHandler:{ _,_ in failures += 1; return !progress.isCancelled }) else { report.skipped=1; return report }
    var last = Date()
    while !progress.isCancelled, let url = files.nextObject() as? URL {
        autoreleasepool {
            guard let res = try? url.resourceValues(forKeys:keys) else { failures += 1; return }
            if res.isSymbolicLink == true || (res.isUbiquitousItem == true && res.ubiquitousItemDownloadingStatus == .notDownloaded) {
                failures += 1; return
            }
            if res.isRegularFile == true, let n = res.fileSize, n > 0 { report.add(url,UInt64(n)) }
        }
        if Date().timeIntervalSince(last) >= 0.85 {
            report.skipped = failures; publish(report); last = Date()
        }
    }
    report.skipped = failures
    return report
}

final class ScannerModel: ObservableObject {
    @Published var report = Report()
    @Published var root: URL?
    @Published var running = false
    @Published var stopped = false
    private var progress = Progress(totalUnitCount:1)
    func cancel() { progress.cancel() }
    func choose() {
        let picker = NSOpenPanel()
        picker.canChooseDirectories = true; picker.canChooseFiles = false
        picker.prompt = "Scan folder"
        guard picker.runModal() == .OK, let url = picker.url else { return }
        root = url; running = true; stopped = false; report = Report()
        let job = Progress(totalUnitCount:1)
        progress = job
        DispatchQueue.global(qos:.utility).async {
            let result = scan(url,job) { partial in
                DispatchQueue.main.async { self.report = partial }
            }
            DispatchQueue.main.async {
                self.report = result; self.stopped = job.isCancelled; self.running = false
            }
        }
    }
}
