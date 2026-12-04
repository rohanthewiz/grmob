import AVFoundation
import UIKit

/// The iOS half of core.TakePhoto (core/photo.go): the system camera, through
/// UIImagePickerController with the `.camera` source.
///
///     core.TakePhoto ──▶ "photo" {id, facing, maxSize}
///                         │
///                         ├─ another request still showing ───────▶ failed "busy"
///                         ├─ no camera (the Simulator, an iPod) ───▶ unavailable
///                         ├─ camera access denied or restricted ───▶ denied
///                         ├─ never asked ─▶ system prompt ─▶ refused ─▶ denied
///                         ▼
///                    picker over the top view controller
///                         │   Cancel ─────────────────────────────▶ cancelled
///                         ▼
///                    background: encode JPEG (scaled + upright if maxSize)
///                         ▼
///                    ◀── host event "photo" {id, status: taken, src, path, mime, width, height}
///
/// # Why UIImagePickerController
///
/// It is the system camera screen — shutter, flash, front/back, the
/// Retake / Use Photo review — and the one Apple still supports for the camera
/// source (PHPickerViewController replaced it only for the library). A
/// viewfinder of grmob's own is CameraView's job.
///
/// # Asking for access
///
/// The picker would ask by itself, but it then shows a black screen with a
/// lock when access is denied, which the app cannot tell from a cancel. So the
/// authorization status is read first and a refusal answered "denied" without
/// presenting anything. NSCameraUsageDescription is in project.yml; without
/// it, iOS terminates the app at the prompt.
///
/// # The file
///
/// Caches/grmob-photos/, as core/photo.go documents: the app's to read and
/// copy, the system's to purge under storage pressure. An unscaled picture is
/// encoded with its orientation in the EXIF tag (as the camera's own file
/// would carry it, and as every loader honours); a scaled one is redrawn
/// upright. Width and height are always the upright size, which is
/// UIImage.size for a picture with an orientation.
@MainActor
final class PhotoCapture: NSObject, UIImagePickerControllerDelegate, UINavigationControllerDelegate {
    static let shared = PhotoCapture()

    var report: ((String, String) -> Void)?

    /// The request whose prompt or picker is showing.
    private struct Pending {
        let id: String
        let maxSize: Int
    }

    private var pending: Pending?

    func handle(_ data: [String: Any]) {
        guard let id = data["id"] as? String, !id.isEmpty else { return }
        // A capture from a live CameraView (CameraRef.Capture) names the view
        // and never opens the picker, so it is not "busy" behind a
        // system-camera request either. The picture is encoded exactly as a
        // picker's is (encode below), so the two produce the same file.
        if let camera = data["camera"] as? String, !camera.isEmpty {
            let maxSize = max(0, (data["maxSize"] as? NSNumber)?.intValue ?? 0)
            GrMobCameras.capture(camera, onImage: { image in
                Task.detached(priority: .userInitiated) {
                    let payload = PhotoCapture.encode(image, maxSize: maxSize, id: id)
                    await MainActor.run { PhotoCapture.shared.report?("photo", payload) }
                }
            }, onFailed: { status, error in
                var reply: [String: Any] = ["status": status]
                if !error.isEmpty { reply["error"] = error }
                PhotoCapture.shared.send(id: id, reply)
            })
            return
        }
        if pending != nil {
            // One camera screen at a time; the one showing carries on.
            send(id: id, ["status": "failed", "error": "busy"])
            return
        }
        // Two checks, because neither is enough alone. The picker's own check
        // is the documented one, but the iOS 26 Simulator passes it with no
        // camera behind it, and AVFoundation then reports access as refused,
        // which turned "there is no camera" into "denied" and sent the app
        // looking for a settings switch that cannot help (seen in
        // TutorialTakePhotoUITests). A default video device is what a camera
        // actually is, and the Simulator has none.
        guard UIImagePickerController.isSourceTypeAvailable(.camera),
              AVCaptureDevice.default(for: .video) != nil
        else {
            send(id: id, ["status": "unavailable"])
            return
        }
        let front = (data["facing"] as? String) == "front"
        // JSON numbers arrive as NSNumber; anything else is no cap.
        let maxSize = max(0, (data["maxSize"] as? NSNumber)?.intValue ?? 0)
        pending = Pending(id: id, maxSize: maxSize)

        switch AVCaptureDevice.authorizationStatus(for: .video) {
        case .authorized:
            present(front: front)
        case .notDetermined:
            AVCaptureDevice.requestAccess(for: .video) { granted in
                // The completion runs on an arbitrary queue.
                Task { @MainActor in
                    if granted {
                        PhotoCapture.shared.present(front: front)
                    } else {
                        PhotoCapture.shared.finish(["status": "denied"])
                    }
                }
            }
        default:
            // .denied, .restricted (parental controls, MDM), and any status a
            // later iOS adds: none of them lets the picker show a camera.
            finish(["status": "denied"])
        }
    }

    private func present(front: Bool) {
        guard pending != nil else { return }
        guard let presenter = Share.shared.topViewController() else {
            finish(["status": "unavailable", "error": "no window to present the camera from"])
            return
        }
        let picker = UIImagePickerController()
        picker.sourceType = .camera
        picker.mediaTypes = ["public.image"]
        picker.cameraCaptureMode = .photo
        if front && UIImagePickerController.isCameraDeviceAvailable(.front) {
            picker.cameraDevice = .front
        }
        picker.delegate = self
        presenter.present(picker, animated: true)
    }

    func imagePickerControllerDidCancel(_ picker: UIImagePickerController) {
        picker.dismiss(animated: true)
        finish(["status": "cancelled"])
    }

    func imagePickerController(_ picker: UIImagePickerController,
                               didFinishPickingMediaWithInfo info: [UIImagePickerController.InfoKey: Any]) {
        picker.dismiss(animated: true)
        guard let request = pending else { return }
        // Free for the next request now: the camera screen has gone, and only
        // the encode remains.
        pending = nil
        guard let image = info[.originalImage] as? UIImage else {
            send(id: request.id, ["status": "failed", "error": "the camera returned no picture"])
            return
        }
        // A 12-megapixel JPEG encode is a few hundred milliseconds, which the
        // main thread must not pay while the picker is animating away.
        Task.detached(priority: .userInitiated) {
            let payload = PhotoCapture.encode(image, maxSize: request.maxSize, id: request.id)
            await MainActor.run { PhotoCapture.shared.report?("photo", payload) }
        }
    }

    /// Clears the pending request and answers it.
    private func finish(_ reply: [String: Any]) {
        guard let request = pending else { return }
        pending = nil
        send(id: request.id, reply)
    }

    private func send(id: String, _ reply: [String: Any]) {
        report?("photo", PhotoCapture.json(reply, id: id))
    }

    nonisolated private static func json(_ reply: [String: Any], id: String) -> String {
        var object = reply
        object["id"] = id
        guard let data = try? JSONSerialization.data(withJSONObject: object),
              let text = String(data: data, encoding: .utf8)
        else { return #"{"id":"\#(id)","status":"failed","error":"unencodable reply"}"# }
        return text
    }

    /// Writes [image] to Caches/grmob-photos and returns the whole reply as
    /// JSON (a String, so it crosses back to the main actor as a Sendable).
    nonisolated private static func encode(_ image: UIImage, maxSize: Int, id: String) -> String {
        // image.size is in points, upright; the camera's image has scale 1,
        // but multiplying keeps this right for any image.
        let width = image.size.width * image.scale
        let height = image.size.height * image.scale
        let longest = max(width, height)

        let jpeg: Data?
        var size = CGSize(width: width, height: height)
        if maxSize > 0 && longest > CGFloat(maxSize) {
            // Scale so the longer edge is exactly maxSize, and redraw: drawing
            // a UIImage applies its orientation, so the result is upright and
            // its EXIF carries none.
            let scale = CGFloat(maxSize) / longest
            size = CGSize(width: max(1, (width * scale).rounded()), height: max(1, (height * scale).rounded()))
            let format = UIGraphicsImageRendererFormat()
            format.scale = 1
            format.opaque = true
            let scaled = UIGraphicsImageRenderer(size: size, format: format).image { _ in
                image.draw(in: CGRect(origin: .zero, size: size))
            }
            jpeg = scaled.jpegData(compressionQuality: 0.9)
        } else {
            jpeg = image.jpegData(compressionQuality: 0.9)
        }
        guard let jpeg else {
            return json(["status": "failed", "error": "the picture could not be encoded"], id: id)
        }

        do {
            let caches = try FileManager.default.url(for: .cachesDirectory, in: .userDomainMask,
                                                     appropriateFor: nil, create: true)
            let dir = caches.appendingPathComponent("grmob-photos", isDirectory: true)
            try FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true)
            // The id restarts with every process; the time keeps names unique
            // across launches, so a Path the app kept never points at a newer
            // picture.
            let stamp = Int(Date().timeIntervalSince1970 * 1000)
            let file = dir.appendingPathComponent("photo-\(stamp)-\(id).jpg")
            try jpeg.write(to: file, options: .atomic)
            return json([
                "status": "taken",
                "src": file.absoluteString,
                "path": file.path,
                "mime": "image/jpeg",
                "width": Int(size.width.rounded()),
                "height": Int(size.height.rounded()),
            ], id: id)
        } catch {
            return json(["status": "failed", "error": "cannot write the picture: \(error.localizedDescription)"], id: id)
        }
    }
}
