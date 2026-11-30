import Foundation
import Vision

// Caller schedules this local-only work away from the main thread.
enum NativeOCR {
    static func recognize(_ imageData: Data) -> String {
        let request = VNRecognizeTextRequest()
        request.recognitionLevel = .accurate
        request.automaticallyDetectsLanguage = true
        do {
            try VNImageRequestHandler(data: imageData).perform([request])
            return request.results?.compactMap { $0.topCandidates(1).first?.string }.joined(separator: "\n") ?? ""
        } catch {
            // Do not log the image or recognized contents.
            return ""
        }
    }
}
