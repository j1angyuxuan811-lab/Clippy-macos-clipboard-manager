import Foundation
@main struct CaptureTests {
 static func main() {
  precondition(CapturePolicy.isSensitive(["org.nspasteboard.ConcealedType"]))
  precondition(CapturePolicy.isSensitive(["org.nspasteboard.TransientType"]))
  precondition(!CapturePolicy.isSensitive(["public.utf8-plain-text"]))
  precondition(CapturePolicy.retryDelay(1) == 0.5)
  precondition(CapturePolicy.retryDelay(20) == 8)
  precondition(!CapturePolicy.shouldRetry(400))
  precondition(!CapturePolicy.shouldRetry(413))
  precondition(CapturePolicy.shouldRetry(401))
  precondition(CapturePolicy.shouldRetry(429))
  precondition(CapturePolicy.shouldRetry(503))
  precondition(CapturePolicy.shouldRetry(nil))
  let completion = CaptureCompletionGate()
  precondition(completion.claim())
  precondition(!completion.claim(), "Late OCR must not capture twice")
  let timeoutCompletion = CaptureCompletionGate()
  precondition(timeoutCompletion.claim())
  precondition(!timeoutCompletion.claim(), "OCR after timeout must be discarded")
  print("native capture policy passed")
 }
}
