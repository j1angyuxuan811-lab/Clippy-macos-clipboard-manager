import AppKit
import WebKit

final class Renderer: NSObject, WKNavigationDelegate {
    let web = WKWebView(frame: NSRect(x: 0, y: 0, width: 36, height: 36))
    func run() {
        web.setValue(false, forKey: "drawsBackground")
        web.navigationDelegate = self
        let svg = try! String(contentsOfFile: CommandLine.arguments[1], encoding: .utf8)
        web.loadHTMLString("<style>html,body{margin:0;background:transparent}svg{display:block;width:36px;height:36px}</style>" + svg, baseURL: nil)
    }
    func webView(_ webView: WKWebView, didFinish navigation: WKNavigation!) {
        DispatchQueue.main.asyncAfter(deadline: .now() + 0.3) {
            webView.takeSnapshot(with: nil) { image, error in
                guard let image, let data = image.tiffRepresentation, let rep = NSBitmapImageRep(data: data), let png = rep.representation(using: .png, properties: [:]) else { fatalError("SVG render failed: \(String(describing:error))") }
                try! png.write(to: URL(fileURLWithPath: CommandLine.arguments[2]))
                NSApp.terminate(nil)
            }
        }
    }
}
let app = NSApplication.shared
app.setActivationPolicy(.accessory)
let renderer = Renderer()
renderer.run()
app.run()
