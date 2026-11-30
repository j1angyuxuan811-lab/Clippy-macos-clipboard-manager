import AppKit
import WebKit

// Runs the production material wrapper and HTML with synthetic records only.
final class Backdrop: NSView {
    var mode = "light"
    override func draw(_ rect: NSRect) {
        (mode == "dark" ? NSColor(calibratedWhite: 0.08, alpha: 1) : NSColor(calibratedRed: 0.94, green: 0.92, blue: 0.87, alpha: 1)).setFill()
        bounds.fill()
        if mode == "complex" {
            for i in 0..<12 {
                NSColor(calibratedHue: CGFloat(i)/12, saturation: 0.5, brightness: 0.65, alpha: 1).setFill()
                NSBezierPath(ovalIn: NSRect(x: i*65-80, y: (i%3)*110-30, width: 300, height: 300)).fill()
            }
            let text = "Clippy / Material study   0123456789" as NSString
            for i in 0..<9 { text.draw(at: NSPoint(x: 55, y: 60+i*47), withAttributes: [.font:NSFont.systemFont(ofSize: 24, weight: .medium),.foregroundColor:NSColor.white.withAlphaComponent(0.7)]) }
        }
    }
}
@main
final class RecordDemo: NSObject, NSApplicationDelegate, WKNavigationDelegate, WKScriptMessageHandler {
    var background: NSWindow!
    var panel: NSPanel!
    var web: WKWebView!
    var backdrop: Backdrop!
    var messages = [[String:Any]]()
    let input = NSTextField(frame:NSRect(x:100,y:25,width:480,height:44))
    let caption = NSTextField(labelWithString: "")
    let root = CommandLine.arguments[1]
    static func main() {
        let app = NSApplication.shared
        let delegate = RecordDemo()
        app.delegate = delegate
        app.setActivationPolicy(.accessory)
        app.run()
    }
    func userContentController(_ controller: WKUserContentController, didReceive message: WKScriptMessage) {
        if let value = message.body as? [String:Any] {
            messages.append(value)
            if value["action"] as? String == "pasteItem" {
                input.stringValue = value["content"] as? String ?? ""
                panel.orderOut(nil)
            }
        }
    }
    func applicationDidFinishLaunching(_ notification: Notification) {
        let origin = NSScreen.main!.visibleFrame.origin
        background = NSWindow(contentRect: NSRect(x:origin.x+120,y:origin.y+100,width:680,height:510), styleMask:[.borderless], backing:.buffered, defer:false)
        backdrop = Backdrop(frame:background.contentView!.bounds)
        background.contentView = backdrop
        input.font=NSFont.systemFont(ofSize:16)
        input.placeholderString="Paste into your notes…"
        backdrop.addSubview(input)
        let sourceTitle=NSTextField(labelWithString:"COPY FROM YOUR NOTES")
        sourceTitle.frame=NSRect(x:100,y:355,width:480,height:24)
        sourceTitle.font=NSFont.systemFont(ofSize:11,weight:.medium)
        sourceTitle.textColor = .secondaryLabelColor
        backdrop.addSubview(sourceTitle)
        let sourceText=NSTextField(wrappingLabelWithString:"Clippy design notes\n\nReview the release checklist")
        sourceText.frame=NSRect(x:100,y:250,width:480,height:100)
        sourceText.font=NSFont.systemFont(ofSize:21,weight:.regular)
        backdrop.addSubview(sourceText)
        caption.frame=NSRect(x:35,y:465,width:620,height:26)
        caption.font=NSFont.systemFont(ofSize:18,weight:.medium)
        backdrop.addSubview(caption)
        background.level = .floating
        background.orderFrontRegardless()
        panel = NSPanel(contentRect:NSRect(x:origin.x+260,y:origin.y+175,width:400,height:360),styleMask:[.titled,.fullSizeContentView,.nonactivatingPanel],backing:.buffered,defer:false)
        panel.titleVisibility = .hidden
        panel.titlebarAppearsTransparent = true
        panel.isOpaque = false
        panel.backgroundColor = .clear
        panel.level = .popUpMenu
        let config = WKWebViewConfiguration()
        config.userContentController.add(self,name:"ClippyBridge")
        let image = try! Data(contentsOf:URL(fileURLWithPath:root+"/assets/AppIcon.icon/Assets/Artwork.png")).base64EncodedString()
        let fixture = """
        const originalFetch=window.fetch.bind(window);
        window.qaCalls=[]; window.qaErrors=[];
        window.addEventListener('error', e=>qaErrors.push(e.message));
        window.addEventListener('unhandledrejection', e=>qaErrors.push(String(e.reason)));
        const records=[
          {id:1,content:'把灵感留在手边，随时接着做。',content_type:'text',source_app_name:'备忘录',created_at:new Date().toISOString(),pinned:0},
          {id:2,content:'https://developer.apple.com/design',content_type:'url',source_app_name:'Safari',created_at:new Date(Date.now()-180000).toISOString(),pinned:0},
          {id:3,content:'',content_type:'image',image_path:'good.png',source_app_name:'预览',created_at:new Date(Date.now()-240000).toISOString(),pinned:0},
          {id:4,content:'',content_type:'image',image_path:'missing.png',source_app_name:'访达',created_at:new Date(Date.now()-300000).toISOString(),pinned:0},
          ...Array.from({length:14},(_,i)=>({id:i+5,content:i%2?'const idea = clipboard.capture();':'整理今天的设计笔记与参考资料',content_type:i%2?'code':'text',source_app_name:'Clippy QA',created_at:new Date(Date.now()-360000-i*60000).toISOString(),pinned:0}))
        ];
        window.fetch=async (url,opts={})=>{
          qaCalls.push([String(url),opts.method||'GET']);
          if(String(url).includes('/images/good.png')) return originalFetch('data:image/png;base64,\(image)');
          if(String(url).includes('/images/')) return new Response('',{status:404});
          let data={};
          if(String(url).includes('/sources')) data={sources:[]};
          else if(String(url).includes('/copy')) data=records.find(r=>r.id===Number(String(url).match(/clips\\/(\\d+)/)[1]));
          else if(String(url).includes('/pin')) records[0].pinned=records[0].pinned?0:1;
          else if(opts.method==='DELETE') records.splice(0,1);
          else if(String(url).includes('/api/clips')) data={clips:records};
          return new Response(JSON.stringify(data),{headers:{'Content-Type':'application/json'}});
        };
        """
        config.userContentController.addUserScript(WKUserScript(source:fixture,injectionTime:.atDocumentStart,forMainFrameOnly:true))
        web=WKWebView(frame:NSRect(x:0,y:0,width:400,height:360),configuration:config)
        web.setValue(false,forKey:"drawsBackground")
        web.navigationDelegate=self
        panel.contentView=makeClippyGlass(content:web)
        background.addChildWindow(panel,ordered:.above)
        panel.orderOut(nil)
        NSApp.activate(ignoringOtherApps:true)
        web.loadFileURL(URL(fileURLWithPath:root+"/ui-prototype/index.html"),allowingReadAccessTo:URL(fileURLWithPath:root+"/ui-prototype"))
    }
    func webView(_ webView: WKWebView, didFinish navigation: WKNavigation!) {
        Task { @MainActor in
            do {
                try await Task.sleep(nanoseconds:500_000_000)
                _ = try await web.evaluateJavaScript("window._onClippyStatus({recording_state:'recording',recording_message:'正在记录'});true")
                let stages:[(String,String)] = [
                    ("1 · Copy a project title", "records.splice(0);records.push({id:101,content:'Clippy design notes',content_type:'text',source_app_name:'Notes',created_at:new Date().toISOString(),pinned:0});clips=[];renderedListKey=null;fetchClips();true"),
                    ("2 · Copy another piece of text", "records.unshift({id:102,content:'Review the release checklist',content_type:'text',source_app_name:'Notes',created_at:new Date().toISOString(),pinned:0});fetchClips();true"),
                    ("3 · Press ⌘⇧V beside your input", "fetchClips();true"),
                    ("4 · Search your clipboard history", "searchInput.value='design';render();true"),
                    ("5 · Press Enter to paste", "clippyKeyboardPasteSelected();true")
                ]
                for (i,stage) in stages.enumerated() {
                    caption.stringValue=stage.0
                    if i < 2 {input.stringValue=i==0 ? "Clippy design notes" : "Review the release checklist"}
                    if i==2 {
                        input.stringValue=""
                        panel.setFrameOrigin(NSPoint(x:background.frame.minX+140,y:background.frame.minY+77))
                        panel.makeKeyAndOrderFront(nil)
                    }
                    _ = try await web.evaluateJavaScript(stage.1)
                    try await Task.sleep(nanoseconds:400_000_000)
                    let rect=background.frame
                    let y=NSScreen.main!.frame.maxY-rect.maxY
                    let capture=Process();capture.executableURL=URL(fileURLWithPath:"/usr/sbin/screencapture")
                    capture.arguments=["-x","-R","\(Int(rect.minX)),\(Int(y)),680,510",root+"/tests/ui-artifacts/flow-\(i).png"]
                    try capture.run();capture.waitUntilExit()
                    guard capture.terminationStatus==0 else {fatalError("Demo capture failed")}
                }
                guard input.stringValue=="Clippy design notes" else {fatalError("Demo paste target incorrect")}
                print("PASS: synthetic copy history → popup → search → native demo input paste")
                NSApp.terminate(nil)
            } catch {fputs("Demo failed: \(error)\n",stderr);exit(1)}
        }
    }
}
