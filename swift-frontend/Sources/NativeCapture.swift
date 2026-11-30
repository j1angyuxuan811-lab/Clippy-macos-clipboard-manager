import Cocoa

// Pasteboard access and queue ownership stay on the main thread. OCR is independent.
final class NativeCapture {
    var token: () -> String = { "" }
    var refreshToken: () -> Void = {}
    private var reportedState = "starting"
    var status: (String, String, String?) -> Void = { _, _, _ in }
    private var timer: Timer?
    private var changeCount = NSPasteboard.general.changeCount
    private var pending: [[String: Any]] = []
    private var sending = false
    private var attempt = 0
    private var settings: [String: Any]?
    private var settingsLoading = false
    private var ticks = 0
    private let ocrQueue = DispatchQueue(label: "clippy.local-ocr", qos: .utility)
    private var ocrBusy = false

    private func publish(_ state: String, _ message: String, _ date: String?) {
        reportedState = state
        status(state, message, date)
    }
    func start() {
        refreshSettings()
        timer = Timer.scheduledTimer(withTimeInterval: 0.2, repeats: true) { [weak self] _ in self?.poll() }
    }
    func stop() { timer?.invalidate(); timer = nil }
    private func poll() {
        ticks += 1
        if ticks % 10 == 0 { refreshSettings() }
        let board = NSPasteboard.general
        guard board.changeCount != changeCount else { return }
        changeCount = board.changeCount // Never reread an old sensitive clipboard after focus changes.
        guard !CapturePolicy.isSensitive((board.types ?? []).map(\.rawValue)) else {
            publish("sensitive", "已跳过敏感剪贴板", nil); return
        }
        guard let app = NSWorkspace.shared.frontmostApplication,
              let bundleID = app.bundleIdentifier, bundleID != Bundle.main.bundleIdentifier else { return }
        // Fail closed until settings are available: an ignored source must never be queued for later.
        guard let settings else { publish("starting", "正在载入采集设置", nil); return }
        if isPaused(settings) { publish("paused", "采集已暂停", nil); return }
        let ignored = settings["ignored_apps"] as? [String] ?? []
        if ignored.contains(where: { $0.caseInsensitiveCompare(bundleID) == .orderedSame }) {
            publish("ignored", "已忽略此应用", nil); return
        }
        let timestamp = ISO8601DateFormatter()
        timestamp.formatOptions = [.withInternetDateTime, .withFractionalSeconds]
        var payload: [String: Any] = ["source_app": bundleID, "source_app_name": app.localizedName ?? bundleID,
                                      "captured_at": timestamp.string(from: Date())]
        if let html = board.string(forType: .html) { payload["html_content"] = html }
        if let rtf = board.data(forType: .rtf) { payload["rtf_data"] = rtf.base64EncodedString() }
        let files = (board.readObjects(forClasses: [NSURL.self], options: [.urlReadingFileURLsOnly: true]) as? [URL] ?? []).filter(\.isFileURL).map(\.path)
        if !files.isEmpty {
            payload["file_paths"] = files; payload["content_type"] = "file"; payload["content"] = files.joined(separator: "\n")
        } else if let data = board.data(forType: .png) ?? board.data(forType: .tiff),
                  let bitmap = NSBitmapImageRep(data: data), let png = bitmap.representation(using: .png, properties: [:]) {
            payload["content_type"] = "image"; payload["image_data"] = png.base64EncodedString(); payload["content"] = "[图片]"
            // Keep an immutable snapshot while OCR runs; other captures continue independently.
            let imagePayload = payload
            let gate = CaptureCompletionGate()
            let complete: (String) -> Void = { [weak self] text in
                guard gate.claim() else { return }
                var result = imagePayload
                result["content"] = text.isEmpty ? "[图片]" : "[图片]\n" + text
                self?.pending.append(result)
                self?.sendNext()
            }
            DispatchQueue.main.asyncAfter(deadline: .now() + 3) { complete("") }
            // One slow Vision request must not create an unlimited queue of screenshot jobs.
            // While it is busy, new images use the same bounded fallback and still get saved.
            if !ocrBusy {
                ocrBusy = true
                ocrQueue.async { [weak self] in
                    let text = NativeOCR.recognize(png)
                    DispatchQueue.main.async {
                        self?.ocrBusy = false
                        complete(text) // Timeout owns the gate once it has fired; late OCR is discarded.
                    }
                }
            }
            return
        } else if let text = board.string(forType: .string), !text.isEmpty {
            payload["content"] = text; payload["content_type"] = "text"
        } else { return }
        pending.append(payload); sendNext()
    }
    private func isPaused(_ config: [String: Any]) -> Bool {
        guard let value = config["paused_until"] as? String else { return false }
        let formatter = ISO8601DateFormatter()
        formatter.formatOptions = [.withInternetDateTime, .withFractionalSeconds]
        let date = formatter.date(from: value) ?? ISO8601DateFormatter().date(from: value)
        return date.map { $0 > Date() } ?? false
    }
    private func refreshSettings() {
        guard !settingsLoading else { return }
        settingsLoading = true
        var request = URLRequest(url: URL(string: "http://127.0.0.1:5100/api/settings")!)
        request.timeoutInterval = 3
        request.setValue(token(), forHTTPHeaderField: "X-Clippy-Token")
        URLSession.shared.dataTask(with: request) { [weak self] data, response, _ in
            DispatchQueue.main.async {
                guard let self else { return }
                self.settingsLoading = false
                guard (response as? HTTPURLResponse)?.statusCode == 200,
                      let data, let config = try? JSONSerialization.jsonObject(with: data) as? [String: Any] else { return }
                self.settings = config
                self.sendNext()
                if self.isPaused(config) { self.publish("paused", "采集已暂停", nil) }
                else if let id = NSWorkspace.shared.frontmostApplication?.bundleIdentifier,
                        (config["ignored_apps"] as? [String] ?? []).contains(where: { $0.caseInsensitiveCompare(id) == .orderedSame }) {
                    self.publish("ignored", "已忽略此应用", nil)
                } else if ["starting", "paused", "ignored"].contains(self.reportedState) {
                    self.publish("recording", "正在记录", nil)
                }
            }
        }.resume()
    }
    private func sendNext() {
        guard !sending else { return }
        // Consume excluded snapshots locally even while the backend is unavailable.
        while let first = pending.first, let settings {
            let id = first["source_app"] as? String ?? ""
            let ignored = (settings["ignored_apps"] as? [String] ?? []).contains { $0.caseInsensitiveCompare(id) == .orderedSame }
            if isPaused(settings) {
                pending.removeFirst(); attempt = 0
                publish("paused", "采集已暂停", nil)
            } else if ignored {
                pending.removeFirst(); attempt = 0
                publish("ignored", "已忽略此应用", nil)
            } else { break }
        }
        guard let payload = pending.first else { return }
        sending = true
        var request = URLRequest(url: URL(string: "http://127.0.0.1:5100/api/capture")!)
        request.httpMethod = "POST"; request.timeoutInterval = 10
        request.setValue("application/json", forHTTPHeaderField: "Content-Type")
        request.setValue(token(), forHTTPHeaderField: "X-Clippy-Token")
        request.httpBody = try? JSONSerialization.data(withJSONObject: payload)
        URLSession.shared.dataTask(with: request) { [weak self] data, response, _ in
            DispatchQueue.main.async {
                guard let self else { return }
                self.sending = false
                if (response as? HTTPURLResponse)?.statusCode == 200 {
                    self.pending.removeFirst(); self.attempt = 0
                    let json = data.flatMap { try? JSONSerialization.jsonObject(with: $0) as? [String: Any] }
                    if json?["skipped"] as? Bool == true {
                        let reason = json?["reason"] as? String ?? "paused"
                        if reason == "privacy_cleared" {
                            self.publish("recording", "已丢弃清空前的待处理内容", nil)
                        } else {
                            self.publish(reason, reason == "ignored" ? "已忽略此应用" : "采集已暂停", nil)
                        }
                    } else { self.publish("recording", "正在记录", payload["captured_at"] as? String) }
                    self.sendNext()
                } else if !CapturePolicy.shouldRetry((response as? HTTPURLResponse)?.statusCode) {
                    self.pending.removeFirst(); self.attempt = 0
                    self.publish("error", "此条剪贴板无法保存，已跳过", nil)
                    self.sendNext()
                } else {
                    if (response as? HTTPURLResponse)?.statusCode == 401 { self.refreshToken() }
                    self.attempt += 1; self.publish("error", "连接失败，正在重试", nil)
                    DispatchQueue.main.asyncAfter(deadline: .now() + CapturePolicy.retryDelay(self.attempt)) { [weak self] in self?.sendNext() }
                }
            }
        }.resume()
    }
}
