"""Run the production placement math against deterministic screen/input geometry."""
from pathlib import Path
import subprocess,tempfile
source=Path('swift-frontend/Sources/ClippyApp.swift').read_text()
start=source.index('    private func preferredPanelOrigin(')
end=source.index('    private func reliableTypingAnchor(',start)
methods=source[start:end]
methods=methods.replace('''        let screen = screenContainingAppKitPoint(anchor) ?? NSScreen.main
        guard let visibleFrame = screen?.visibleFrame else {
            return anchor
        }''','        let visibleFrame = testVisibleFrame')
program='''import AppKit
final class PlacementTest {
 let testVisibleFrame = NSRect(x:0,y:0,width:1440,height:900)
'''+methods+'''
 func run() {
  let panel = NSSize(width:400,height:360)
  let anchor = NSPoint(x:600,y:250)
  let inferred = inferredCaretAvoidanceRect(anchor:anchor,panelSize:panel,visibleFrame:testVisibleFrame)
  let input = NSRect(x:500,y:230,width:400,height:32)
  let avoid = inputAvoidanceRect(focusedFrame:input,inferredRect:inferred,visibleFrame:testVisibleFrame)
  precondition(avoid == input, "Known input must not be inflated into a distant avoidance band")
  let origin = preferredPanelOrigin(anchor:anchor,panelSize:panel,avoidRect:avoid)
  precondition(origin.y - input.maxY == 8, "Panel must sit 8pt above a known input")
  precondition(inferred.height <= 40, "Unknown input fallback must remain near the caret")
  let topInput=NSRect(x:500,y:800,width:400,height:32)
  let below=preferredPanelOrigin(anchor:NSPoint(x:600,y:815),panelSize:panel,avoidRect:topInput)
  precondition(topInput.minY - (below.y+panel.height) == 8, "Top-edge input must place panel below with 8pt gap")
  for x in [10.0,1430.0] {
   let point=preferredPanelOrigin(anchor:NSPoint(x:x,y:250),panelSize:panel,avoidRect:nil)
   precondition(point.x>=8 && point.x+panel.width<=1432, "Panel must remain within screen edges")
  }
  print("PASS: close input placement, compact fallback, top and side screen edges")
 }
}
PlacementTest().run()
'''
with tempfile.TemporaryDirectory(prefix='clippy-placement-') as tmp:
 p=Path(tmp)/'main.swift';p.write_text(program)
 subprocess.run(['swift',str(p)],check=True)
