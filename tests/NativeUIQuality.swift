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
final class Quality: NSObject, NSApplicationDelegate, WKNavigationDelegate, WKScriptMessageHandler {
    var background: NSWindow!
    var panel: NSPanel!
    var web: WKWebView!
    var backdrop: Backdrop!
    var messages = [[String:Any]]()
    let root = CommandLine.arguments[1]
    static func main() {
        let app = NSApplication.shared
        let delegate = Quality()
        app.delegate = delegate
        app.setActivationPolicy(.accessory)
        app.run()
    }
    func userContentController(_ controller: WKUserContentController, didReceive message: WKScriptMessage) {
        if let value = message.body as? [String:Any] { messages.append(value) }
    }
    func applicationDidFinishLaunching(_ notification: Notification) {
        let origin = NSScreen.main!.visibleFrame.origin
        background = NSWindow(contentRect: NSRect(x:origin.x+120,y:origin.y+100,width:680,height:510), styleMask:[.borderless], backing:.buffered, defer:false)
        backdrop = Backdrop(frame:background.contentView!.bounds)
        background.contentView = backdrop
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
          else if(String(url).includes('/copy')) data=records[0];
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
        panel.makeKeyAndOrderFront(nil)
        NSApp.activate(ignoringOtherApps:true)
        web.loadFileURL(URL(fileURLWithPath:root+"/ui-prototype/index.html"),allowingReadAccessTo:URL(fileURLWithPath:root+"/ui-prototype"))
    }
    func webView(_ webView: WKWebView, didFinish navigation: WKNavigation!) {
        Task { @MainActor in
            do {
                try await Task.sleep(nanoseconds:700_000_000)
                let assertion = """
                const row=document.querySelector('[data-id="1"]');
                await fetchClips(); await new Promise(r=>setTimeout(r,2300));
                if(row!==document.querySelector('[data-id="1"]')) throw Error('Polling replaced row');
                if(qaCalls.filter(c=>c[0].includes('/images/missing.png')).length!==1) throw Error('Missing image retry loop');
                if(!document.querySelector('.clip-image')?.naturalWidth) throw Error('Real image did not decode');
                if(!document.querySelector('[data-image-id="4"]').textContent.includes('不存在')) throw Error('Missing state not shown');
                let buttons=row.querySelectorAll('.clip-actions button');
                buttons[0].click(); if(!document.getElementById('preview-dialog').open) throw Error('Preview'); document.getElementById('preview-dialog').close();
                buttons[1].click(); if(!document.getElementById('snippet-dialog').open) throw Error('Snippet'); document.getElementById('snippet-dialog').close();
                buttons[2].click(); await new Promise(r=>setTimeout(r,100));
                buttons[3].click(); await new Promise(r=>setTimeout(r,100));
                if(!clips.find(c=>c.id===1).pinned) throw Error('Pin');
                document.querySelector('[data-id="1"] .clip-actions button.danger').click(); await new Promise(r=>setTimeout(r,100));
                if(clips.some(c=>c.id===1)) throw Error('Delete');
                await undoDelete();
                if(qaErrors.length) throw Error(qaErrors.join('; '));
                return {stableRows:true,decodedImage:true,missingState:true,fiveActions:true,errors:qaErrors};
                """
                let result: Any = try await withCheckedThrowingContinuation { continuation in
                    web.callAsyncJavaScript(assertion,arguments:[:],in:nil,in:.page) { result in continuation.resume(with:result) }
                }
                guard messages.contains(where:{$0["action"] as? String == "copyItem"}) else { fatalError("Copy bridge not reached") }
                print("UI behavior:",result as Any)
                _ = try await web.evaluateJavaScript("toast.classList.remove('show');window._onClippyStatus({recording_state:'recording',recording_message:'正在记录'});")
                panel.ignoresMouseEvents = true
                for mode in ["light","dark","complex"] {
                    _ = try await web.evaluateJavaScript("list.scrollTop=0;true")
                    backdrop.mode=mode;backdrop.needsDisplay=true
                    let appearance=NSAppearance(named:mode == "dark" ? .darkAqua : .aqua)!
                    NSApp.appearance=appearance;panel.appearance=appearance;background.appearance=appearance
                    try await Task.sleep(nanoseconds:800_000_000)
                    let process=Process();process.executableURL=URL(fileURLWithPath:"/usr/sbin/screencapture")
                    process.arguments=["-x","-o","-l",String(panel.windowNumber),root+"/tests/ui-artifacts/"+mode+".png"]
                    try process.run();process.waitUntilExit()
                    guard process.terminationStatus==0 else { fatalError("Screenshot failed") }
                    print("Captured",mode)
                    if mode == "light" {
                        for (name, script) in [("demo-preview", "showPreview(3);true"), ("demo-search", "document.getElementById('preview-dialog').close();searchInput.value='资料';render();true")] {
                            _ = try await web.evaluateJavaScript(script)
                            try await Task.sleep(nanoseconds:300_000_000)
                            let capture=Process();capture.executableURL=URL(fileURLWithPath:"/usr/sbin/screencapture")
                            capture.arguments=["-x","-o","-l",String(panel.windowNumber),root+"/tests/ui-artifacts/"+name+".png"]
                            try capture.run();capture.waitUntilExit()
                            guard capture.terminationStatus==0 else {fatalError("Demo capture failed")}
                        }
                        _ = try await web.evaluateJavaScript("searchInput.value='';render();true")
                    }

                }
                NSApp.terminate(nil)
            } catch { fputs("UI QA failed: \(error)\n",stderr); exit(1) }
        }
    }
}
