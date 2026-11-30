import AppKit
import Carbon.HIToolbox
let app=NSApplication.shared
app.setActivationPolicy(.regular)
let window=NSWindow(contentRect:NSRect(x:150,y:200,width:440,height:100),styleMask:[.titled],backing:.buffered,defer:false)
window.title="Clippy shortcut regression input"
let field=NSTextField(frame:NSRect(x:20,y:30,width:400,height:30));field.stringValue="Synthetic input — shortcut check"
window.contentView!.addSubview(field)
window.makeKeyAndOrderFront(nil);window.makeFirstResponder(field);app.activate(ignoringOtherApps:true)
func visible()->Bool {
 let rows=CGWindowListCopyWindowInfo([.optionOnScreenOnly,.excludeDesktopElements],kCGNullWindowID) as? [[String:Any]] ?? []
 return rows.contains{($0[kCGWindowOwnerName as String] as? String)=="Clippy" && (($0[kCGWindowBounds as String] as? [String:Any])?["Width"] as? Double)==400}
}
func checkInputGap() {
 let rows=CGWindowListCopyWindowInfo([.optionOnScreenOnly,.excludeDesktopElements],kCGNullWindowID) as? [[String:Any]] ?? []
 guard let row=rows.first(where:{($0[kCGWindowOwnerName as String] as? String)=="Clippy" && (($0[kCGWindowBounds as String] as? [String:Any])?["Width"] as? Double)==400}),
       let bounds=row[kCGWindowBounds as String] as? [String:Double] else { return }
 let input=window.convertToScreen(field.frame)
 let panelBottom=NSScreen.main!.frame.maxY-bounds["Y"]!-bounds["Height"]!
 let gap=panelBottom-input.maxY
 guard gap >= 0 && gap <= 16 else { fputs("FAIL: input-panel gap \(gap)pt is too large\n",stderr);exit(1) }
 print("Input-panel visual gap:",gap,"pt")
}
func press(repeats: Int = 0) {
 let source=CGEventSource(stateID:.combinedSessionState)
 for down in [true,false] {
  let e=CGEvent(keyboardEventSource:source,virtualKey:CGKeyCode(kVK_ANSI_V),keyDown:down)!
  e.flags=[.maskCommand,.maskShift];e.post(tap:.cghidEventTap)
  if down {
   for _ in 0..<repeats {
    let repeated=CGEvent(keyboardEventSource:source,virtualKey:CGKeyCode(kVK_ANSI_V),keyDown:true)!
    repeated.flags=[.maskCommand,.maskShift]
    repeated.setIntegerValueField(.keyboardEventAutorepeat,value:1)
    repeated.post(tap:.cghidEventTap)
   }
  }
 }
}
var opened = false
DispatchQueue.main.asyncAfter(deadline:.now()+1){print("Before:",visible());press()}
DispatchQueue.main.asyncAfter(deadline:.now()+2){opened = visible();print("After first shortcut:",opened);if opened {checkInputGap()};press()}
DispatchQueue.main.asyncAfter(deadline:.now()+3){
 let closed = !visible();print("After second shortcut:",!closed)
 if !opened || !closed { fputs("FAIL: one shortcut press must open and the next must close\n",stderr);exit(1) }
 press(repeats:3)
}
DispatchQueue.main.asyncAfter(deadline:.now()+4){
 guard visible() else { fputs("FAIL: repeat events toggled panel closed\n",stderr);exit(1) }
 print("Repeated keydown: panel remains visible")
 for down in [true,false] {CGEvent(keyboardEventSource:nil,virtualKey:CGKeyCode(kVK_Escape),keyDown:down)!.post(tap:.cghidEventTap)}
}
DispatchQueue.main.asyncAfter(deadline:.now()+5){
 guard !visible() else { fputs("FAIL: Escape did not close panel\n",stderr);exit(1) }
 print("PASS: input-field shortcut, repeat protection and Escape")
 NSApp.terminate(nil)
}
app.run()
