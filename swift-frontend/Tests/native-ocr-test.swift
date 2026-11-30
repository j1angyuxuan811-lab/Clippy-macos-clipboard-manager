import Cocoa
import Vision

// Uses only a generated image; never touches NSPasteboard or persisted history.
@main struct OCRTests {
    static func main() {
        let image = NSImage(size: NSSize(width: 1000, height: 200))
        image.lockFocus()
        NSColor.white.setFill()
        NSRect(x: 0, y: 0, width: 1000, height: 200).fill()
        ("CLIPPY LOCAL OCR 12345" as NSString).draw(at: NSPoint(x: 30, y: 70), withAttributes: [
            .font: NSFont.systemFont(ofSize: 50), .foregroundColor: NSColor.black
        ])
        image.unlockFocus()
        let bitmap = NSBitmapImageRep(data: image.tiffRepresentation!)!
        let png = bitmap.representation(using: .png, properties: [:])!
        var result: String?
        DispatchQueue.global(qos: .utility).async {
            let recognized = NativeOCR.recognize(png)
            DispatchQueue.main.async { result = recognized }
        }
        let deadline = Date().addingTimeInterval(30)
        while result == nil && Date() < deadline {
            RunLoop.main.run(until: Date().addingTimeInterval(0.05))
        }
        guard let result else {
            fputs("Synthetic OCR timed out in this environment\n", stderr)
            exit(2)
        }
        precondition(result.contains("CLIPPY") && result.contains("12345"), "Synthetic OCR failed")
        print("synthetic local Vision OCR passed")
    }
}
