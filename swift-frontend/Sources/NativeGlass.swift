import AppKit

/// A single system-material surface containing the transparent WebKit UI.
func makeClippyGlass(content: NSView) -> NSView {
    content.autoresizingMask = [.width, .height]
    if #available(macOS 26.0, *) {
        let glass = NSGlassEffectView(frame: content.frame)
        glass.autoresizingMask = [.width, .height]
        glass.style = .regular
        glass.cornerRadius = 22
        glass.contentView = content
        return glass
    }
    let material = NSVisualEffectView(frame: content.frame)
    material.autoresizingMask = [.width, .height]
    material.material = .popover
    material.blendingMode = .behindWindow
    material.state = .active
    material.wantsLayer = true
    material.layer?.cornerRadius = 22
    material.layer?.masksToBounds = true
    material.addSubview(content)
    return material
}
