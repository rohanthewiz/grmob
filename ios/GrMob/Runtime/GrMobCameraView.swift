import AVFoundation
import SwiftUI
import UIKit

// The iOS half of core.CameraView's live preview: an AVCaptureSession with an
// AVCapturePhotoOutput, drawn by an AVCaptureVideoPreviewLayer that fills the
// view's box, under the overlay.
//
//	ZStack (Renderer.swift: the node's style, size, black fill)
//	├─ GrMobCameraPreview → UIView backed by the preview layer
//	└─ PlainChildren(node)                 the overlay, on top
//
// # What decides whether the session runs
//
// The node's `active` prop, camera authorization and the facing, as on the
// other hosts. updateUIView re-reads them on every pass and the controller
// starts, stops or switches only when they change. A failure is remembered
// with the facing it was for and not retried until the facing or `active`
// changes, so an app echoing onCameraError into state cannot loop.
//
// # Threads
//
// AVCaptureSession's configuration and startRunning block, so they run on the
// controller's own serial queue; everything the view reads (failed,
// boundFacing) is main-actor state, written back with a hop. The photo
// delegate is called on an AVFoundation queue and hops to main to answer.
//
// # Orientation
//
// AVCaptureDevice.RotationCoordinator (iOS 17, the deployment floor) gives
// the angle that makes the preview and the picture level with the horizon as
// the phone is held. The capture angle is set on the photo connection just
// before each shot, so the picture's EXIF orientation is right and the app
// layer's encode (App/PhotoCapture.swift) draws it upright.
//
// # Capture
//
// The app layer owns the "photo" event and its reply. It finds this view's
// controller through GrMobCameras by the node's cameraId and asks for a
// UIImage, which it then encodes exactly as it encodes a system-camera
// picture — same directory, same cap, same reply.

/// CameraView's live previews by cameraId, for Capture.
@MainActor
enum GrMobCameras {
    private static var live: [String: GrMobCameraController] = [:]

    static func register(_ id: String, _ controller: GrMobCameraController) {
        live[id] = controller
    }

    static func unregister(_ id: String, _ controller: GrMobCameraController) {
        if live[id] === controller { live[id] = nil }
    }

    /// Takes a picture from the preview registered as `cameraId`. Exactly one
    /// of the two callbacks runs, on the main actor; `onFailed` gets a
    /// core.PhotoStatus value and a message.
    static func capture(_ cameraId: String,
                        onImage: @escaping @MainActor (UIImage) -> Void,
                        onFailed: @escaping @MainActor (String, String) -> Void) {
        guard let controller = live[cameraId] else {
            onFailed("unavailable", "no CameraView on screen for this ref")
            return
        }
        controller.capture(onImage: onImage, onFailed: onFailed)
    }
}

/// One preview's session and state.
@MainActor
final class GrMobCameraController: NSObject {
    let previewLayer: AVCaptureVideoPreviewLayer
    private let session = AVCaptureSession()
    private let output = AVCapturePhotoOutput()
    /// Configuration and start/stop, which block.
    private let queue = DispatchQueue(label: "com.grmob.camera")

    private var input: AVCaptureDeviceInput?
    private var rotation: AVCaptureDevice.RotationCoordinator?
    private var rotationObservation: NSKeyValueObservation?

    /// The facing the session is configured for, or "" when it is not.
    private(set) var boundFacing = ""
    /// Numbers each start and stop, so a late answer is recognised as stale.
    private var generation = 0
    private(set) var failed = ""
    private var failedFacing = ""

    var errorCallback = ""
    /// The cameraId this controller is registered under, so a node whose id
    /// changes leaves no stale entry behind.
    var registeredID = ""
    var report: ((String, String) -> Void)?
    var flash = false

    /// The capture in flight's callbacks. One at a time: a second Capture
    /// while one is being taken is answered "busy".
    private var shot: (onImage: @MainActor (UIImage) -> Void, onFailed: @MainActor (String, String) -> Void)?

    override init() {
        previewLayer = AVCaptureVideoPreviewLayer(session: session)
        previewLayer.videoGravity = .resizeAspectFill
        super.init()
    }

    /// Brings the session in line with the node's props.
    func sync(active: Bool, facing: String) {
        if !active {
            stop()
            // Off and on again is how an app retries.
            failed = ""
            failedFacing = ""
            return
        }
        if boundFacing == facing { return }
        if !failed.isEmpty && failedFacing == facing { return }
        // A device first, authorization second: the iOS 26 Simulator has no
        // camera and reports access as refused, and "denied" would send the
        // app to a settings switch that cannot help (the same ordering
        // App/PhotoCapture.swift needed).
        guard AVCaptureDevice.default(for: .video) != nil else {
            fail("unavailable", facing)
            return
        }
        switch AVCaptureDevice.authorizationStatus(for: .video) {
        case .authorized:
            start(facing: facing)
        case .notDetermined:
            let mine = generation
            AVCaptureDevice.requestAccess(for: .video) { granted in
                Task { @MainActor in
                    guard mine == self.generation else { return }
                    if granted { self.start(facing: facing) } else { self.fail("denied", facing) }
                }
            }
        default:
            fail("denied", facing)
        }
    }

    private func fail(_ reason: String, _ facing: String) {
        if failed == reason && failedFacing == facing { return }
        failed = reason
        failedFacing = facing
        if !errorCallback.isEmpty { report?(errorCallback, reason) }
    }

    private func start(facing: String) {
        generation += 1
        let mine = generation
        let position: AVCaptureDevice.Position = facing == "front" ? .front : .back
        // No device is the Simulator, and an iPad model without that camera.
        guard let device = AVCaptureDevice.default(.builtInWideAngleCamera, for: .video, position: position)
                ?? AVCaptureDevice.default(for: .video)
        else {
            fail("unavailable", facing)
            return
        }
        let newInput: AVCaptureDeviceInput
        do {
            newInput = try AVCaptureDeviceInput(device: device)
        } catch {
            fail(error.localizedDescription, facing)
            return
        }
        let session = self.session
        let output = self.output
        let oldInput = input
        queue.async {
            session.beginConfiguration()
            session.sessionPreset = .photo
            if let oldInput { session.removeInput(oldInput) }
            var ok = session.canAddInput(newInput)
            if ok { session.addInput(newInput) }
            if ok && !session.outputs.contains(output) {
                ok = session.canAddOutput(output)
                if ok { session.addOutput(output) }
            }
            session.commitConfiguration()
            if ok && !session.isRunning { session.startRunning() }
            Task { @MainActor in
                guard mine == self.generation else { return }
                guard ok else {
                    self.fail("unavailable", facing)
                    return
                }
                self.input = newInput
                self.boundFacing = facing
                self.failed = ""
                self.failedFacing = ""
                self.followRotation(of: device)
                // The front preview is mirrored by the connection by default,
                // as the system camera's is; the photo is not.
            }
        }
    }

    private func followRotation(of device: AVCaptureDevice) {
        let coordinator = AVCaptureDevice.RotationCoordinator(device: device, previewLayer: previewLayer)
        rotation = coordinator
        previewLayer.connection?.videoRotationAngle = coordinator.videoRotationAngleForHorizonLevelPreview
        rotationObservation = coordinator.observe(\.videoRotationAngleForHorizonLevelPreview, options: [.new]) { [weak self] coordinator, _ in
            let angle = coordinator.videoRotationAngleForHorizonLevelPreview
            Task { @MainActor in self?.previewLayer.connection?.videoRotationAngle = angle }
        }
    }

    func stop() {
        generation += 1
        boundFacing = ""
        rotationObservation = nil
        rotation = nil
        let session = self.session
        queue.async {
            if session.isRunning { session.stopRunning() }
        }
        if let shot {
            self.shot = nil
            shot.onFailed("failed", "the camera stopped before the picture was taken")
        }
    }

    func capture(onImage: @escaping @MainActor (UIImage) -> Void,
                 onFailed: @escaping @MainActor (String, String) -> Void) {
        guard !boundFacing.isEmpty else {
            switch failed {
            case "denied", "unavailable": onFailed(failed, "")
            case "": onFailed("failed", "the camera is not running")
            default: onFailed("failed", failed)
            }
            return
        }
        guard shot == nil else {
            onFailed("failed", "busy")
            return
        }
        shot = (onImage, onFailed)
        if let connection = output.connection(with: .video), let rotation {
            connection.videoRotationAngle = rotation.videoRotationAngleForHorizonLevelCapture
        }
        let settings = AVCapturePhotoSettings(format: [AVVideoCodecKey: AVVideoCodecType.jpeg])
        if output.supportedFlashModes.contains(.on) {
            settings.flashMode = flash ? .on : .off
        }
        output.capturePhoto(with: settings, delegate: self)
    }
}

extension GrMobCameraController: AVCapturePhotoCaptureDelegate {
    nonisolated func photoOutput(_ output: AVCapturePhotoOutput,
                                 didFinishProcessingPhoto photo: AVCapturePhoto,
                                 error: Error?) {
        // Decoded here, off the main actor: the data carries its EXIF
        // orientation and UIImage(data:) reads it into imageOrientation.
        let image = error == nil ? photo.fileDataRepresentation().flatMap(UIImage.init(data:)) : nil
        let message = error?.localizedDescription ?? "the picture could not be read"
        Task { @MainActor in
            guard let shot = self.shot else { return }
            self.shot = nil
            if let image { shot.onImage(image) } else { shot.onFailed("failed", message) }
        }
    }
}

/// The UIView whose layer is the preview layer, so the layer follows the
/// view's frame without layout code.
final class GrMobCameraPreviewUIView: UIView {
    var controller: GrMobCameraController?

    override func layoutSubviews() {
        super.layoutSubviews()
        controller?.previewLayer.frame = bounds
    }
}

/// The preview surface for one CameraView node. The overlay is not drawn
/// here; Renderer.swift draws it over this.
struct GrMobCameraPreview: UIViewRepresentable {
    let node: GrMobNode
    @Environment(\.grMobRuntime) private var runtime

    func makeUIView(context: Context) -> GrMobCameraPreviewUIView {
        let view = GrMobCameraPreviewUIView()
        view.clipsToBounds = true
        let controller = GrMobCameraController()
        view.controller = controller
        view.layer.addSublayer(controller.previewLayer)
        return view
    }

    func updateUIView(_ view: GrMobCameraPreviewUIView, context: Context) {
        guard let controller = view.controller else { return }
        // Re-read every pass: callback ids are positional.
        controller.errorCallback = node.stringProp("onCameraError")
        let runtime = self.runtime
        controller.report = { cb, value in runtime?.textChanged(cb, value) }
        controller.flash = node.boolProp("flash")
        let id = node.stringProp("cameraId")
        if id != controller.registeredID {
            if !controller.registeredID.isEmpty { GrMobCameras.unregister(controller.registeredID, controller) }
            controller.registeredID = id
        }
        if !id.isEmpty { GrMobCameras.register(id, controller) }
        // Missing means true, as on Android: Go always sends it.
        let active = node.props["active"] as? Bool ?? true
        let facing = node.stringProp("facing") == "front" ? "front" : "rear"
        controller.sync(active: active, facing: facing)
    }

    static func dismantleUIView(_ view: GrMobCameraPreviewUIView, coordinator: ()) {
        guard let controller = view.controller else { return }
        controller.stop()
        // The id is not known here (the node is gone with the view), so the
        // registry is swept for this controller instead.
        GrMobCameras.unregisterAll(controller)
    }
}

extension GrMobCameras {
    static func unregisterAll(_ controller: GrMobCameraController) {
        // Linear in the number of previews on screen, which is one.
        for (id, c) in live where c === controller { live[id] = nil }
    }
}
