import AppKit
let dir = "Pulse.iconset"
try FileManager.default.createDirectory(atPath:dir,withIntermediateDirectories:true)
for size in [16,32,128,256,512] {
    for scale in [1,2] {
        let n = size*scale
        let bitmap = NSBitmapImageRep(bitmapDataPlanes:nil,pixelsWide:n,pixelsHigh:n,bitsPerSample:8,samplesPerPixel:4,hasAlpha:true,isPlanar:false,colorSpaceName:.deviceRGB,bytesPerRow:0,bitsPerPixel:0)!
        NSGraphicsContext.saveGraphicsState()
        NSGraphicsContext.current = NSGraphicsContext(bitmapImageRep:bitmap)!
        NSGraphicsContext.current!.cgContext.scaleBy(x:CGFloat(n)/100,y:CGFloat(n)/100)
        let square = NSBezierPath(roundedRect:NSRect(x:5,y:5,width:90,height:90),xRadius:21,yRadius:21)
        NSGradient(starting:NSColor(red:0.7,green:0.45,blue:1,alpha:1),ending:NSColor(red:0.22,green:0.09,blue:0.8,alpha:1))!.draw(in:square,angle:-45)
        let wave = NSBezierPath()
        wave.move(to:NSPoint(x:15,y:47))
        for (x,y) in [(30,47),(41,77),(56,22),(68,61),(75,47),(85,47)] {
            wave.line(to:NSPoint(x:CGFloat(x),y:CGFloat(y)))
        }
        wave.lineWidth = 5; wave.lineCapStyle = .round; wave.lineJoinStyle = .round
        NSColor.white.setStroke(); wave.stroke()
        NSGraphicsContext.restoreGraphicsState()
        let filename = "icon_\(size)x\(size)" + (scale == 2 ? "@2x" : "") + ".png"
        try bitmap.representation(using:.png,properties:[:])!.write(to:URL(fileURLWithPath:dir+"/"+filename))
    }
}
