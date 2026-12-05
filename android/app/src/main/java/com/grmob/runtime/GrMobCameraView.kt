package com.grmob.runtime

import android.Manifest
import android.content.Context
import android.content.pm.PackageManager
import android.os.SystemClock
import android.util.Log
import android.util.Size
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.camera.core.CameraSelector
import androidx.camera.core.ExperimentalGetImage
import androidx.camera.core.ImageAnalysis
import androidx.camera.core.ImageCapture
import androidx.camera.core.ImageCaptureException
import androidx.camera.core.ImageProxy
import androidx.camera.core.Preview
import androidx.camera.core.UseCase
import androidx.camera.core.resolutionselector.ResolutionSelector
import androidx.camera.core.resolutionselector.ResolutionStrategy
import androidx.camera.lifecycle.ProcessCameraProvider
import androidx.camera.view.PreviewView
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.viewinterop.AndroidView
import androidx.core.content.ContextCompat
import androidx.lifecycle.LifecycleOwner
import androidx.lifecycle.compose.LocalLifecycleOwner
import com.google.mlkit.vision.barcode.BarcodeScanner
import com.google.mlkit.vision.barcode.BarcodeScannerOptions
import com.google.mlkit.vision.barcode.BarcodeScanning
import com.google.mlkit.vision.barcode.common.Barcode
import com.google.mlkit.vision.common.InputImage
import java.io.File
import java.util.concurrent.ExecutorService
import java.util.concurrent.Executors

// The Android half of core.CameraView's live preview: CameraX's Preview and
// ImageCapture use cases bound to the Activity's lifecycle, drawn by a
// PreviewView that fills the view's box, under the overlay.
//
//	Box (Renderer.kt: the node's style, size, black fill)
//	├─ GrMobCameraPreview → AndroidView(PreviewView)   matchParentSize
//	└─ RenderChildren(node)                            the overlay, on top
//
// # What decides whether the camera runs
//
// Three inputs, and a bind happens only when all three say so: the node's
// `active` prop, the CAMERA permission, and the facing. A change to any of
// them re-runs the bind effect. Binding is asynchronous (the camera provider
// is a future), so each attempt is numbered and a late answer for a facing
// that is no longer wanted is dropped rather than bound.
//
// A failure is remembered with the facing it was for and not retried until
// the facing or `active` changes, for the reason the browser host gives: an
// app that echoes onCameraError into state re-renders, and a retry on every
// recomposition would loop with it.
//
// # Lifecycle
//
// bindToLifecycle with the Activity as owner: CameraX itself closes the
// camera when the Activity stops and reopens it on start, which is what keeps
// the camera-in-use indicator off in the background. Leaving the tree, or
// `active` going false, unbinds this view's own use cases (never
// `unbindAll`: another CameraView may be bound).
//
// # Capture
//
// The app layer (PhotoCapture.kt) owns the "photo" event and the reply; it
// finds this view through [GrMobCameras] by the node's cameraId and asks it to
// save a picture to a file. CameraX writes the EXIF orientation from the
// target rotation set just before the shot, and PhotoCapture's own prepare
// step turns it upright and applies the size cap — the same code the system
// camera path's pictures go through, so the two produce the same file.
//
// # Scanning (core.OnBarcode)
//
// A node with a "barcodes" prop is a scanner: a third use case, ImageAnalysis,
// is bound beside Preview and ImageCapture, and each frame it delivers goes to
// ML Kit's barcode scanner, built for exactly the formats named.
//
//	camera ─┬─ Preview ──────▶ PreviewView (what the person sees)
//	        ├─ ImageCapture ─▶ Capture's file
//	        └─ ImageAnalysis ─▶ analyzer thread ─▶ ML Kit ─▶ main: report()
//	                (keep only latest)    (one frame in flight at a time)
//
// KEEP_ONLY_LATEST plus closing each frame only once ML Kit has answered
// means one frame is ever in flight: a slow detector drops frames rather than
// queueing them, so what it reads is always close to what is on screen.
//
// A code is reported when it comes into view and again only after it has been
// out of view for BARCODE_QUIET_MS (core.BarcodeQuietMs); see
// [GrMobCameraHolder.reportCodes]. The formats string is part of what a bind is
// for, so changing them rebuilds the use cases (and the scanner) the way
// changing the facing does. A device that cannot run all three use cases
// together binds Preview and ImageAnalysis alone: on a scanner the scanning is
// the point, and Capture then answers "failed" with the reason.

/** CameraView's live previews by cameraId, for Capture. Main thread only. */
object GrMobCameras {
    private val live = HashMap<String, GrMobCameraHolder>()

    internal fun register(id: String, holder: GrMobCameraHolder) {
        live[id] = holder
    }

    internal fun unregister(id: String, holder: GrMobCameraHolder) {
        // Only if it is still this holder: a recomposition can register the
        // new holder under the same id before the old one's dispose runs.
        if (live[id] === holder) live.remove(id)
    }

    /**
     * Saves a picture from the preview registered as [cameraId] into [file],
     * then calls [onSaved] — or [onFailed] with a core.PhotoStatus value and
     * a message. Exactly one of the two runs, on the main thread.
     */
    fun capture(cameraId: String, file: File, onSaved: (File) -> Unit, onFailed: (String, String) -> Unit) {
        val holder = live[cameraId]
        if (holder == null) {
            onFailed("unavailable", "no CameraView on screen for this ref")
            return
        }
        holder.capture(file, onSaved, onFailed)
    }
}

/** One preview's state, remembered across recompositions. */
internal class GrMobCameraHolder {
    var appContext: Context? = null
    var previewView: PreviewView? = null
    private var provider: ProcessCameraProvider? = null
    private var preview: Preview? = null
    private var imageCapture: ImageCapture? = null
    private var analysis: ImageAnalysis? = null
    private var scanner: BarcodeScanner? = null

    /**
     * The analyzer's thread: ML Kit is handed frames from here, off the main
     * thread, so a busy UI never delays a frame and a slow frame never
     * stalls the UI. One per holder, made on the first scanner bind.
     */
    private var analyzerThread: ExecutorService? = null

    /** The node's "barcodes" prop as of the latest composition; "" when it is not a scanner. */
    var scanFormats = ""

    /** The formats the bound use cases scan for, or "" when none scan. */
    private var boundFormats = ""

    /** The node's onBarcode callback id as of the latest composition. */
    var barcodeCallback = ""

    /** Each code's last sighting (elapsedRealtime ms), by "format\ntext". Main thread only. */
    private val lastSeen = HashMap<String, Long>()

    /** Why Capture cannot run while a scanner bound without ImageCapture, else "". */
    private var captureMissing = ""

    /** The facing currently bound, or "" when nothing is. */
    var boundFacing = ""
        private set

    /** Numbers each bind and unbind, so a late provider answer is recognised as stale. */
    private var generation = 0

    var failed = ""
        private set
    private var failedFacing = ""

    /** The node's onCameraError callback id as of the latest composition. */
    var errorCallback = ""
    var report: ((String, String) -> Unit)? = null
    var flash = false
        set(value) {
            field = value
            imageCapture?.flashMode = if (value) ImageCapture.FLASH_MODE_ON else ImageCapture.FLASH_MODE_OFF
        }

    fun clearFailure() {
        failed = ""
        failedFacing = ""
    }

    fun fail(reason: String, facing: String) {
        if (failed == reason && failedFacing == facing) return
        failed = reason
        failedFacing = facing
        val cb = errorCallback
        if (cb.isNotEmpty()) report?.invoke(cb, reason)
    }

    fun bind(context: Context, owner: LifecycleOwner, facing: String) {
        if (boundFacing == facing && boundFormats == scanFormats) return
        if (failed.isNotEmpty() && failedFacing == facing) return
        // Captured now: the composition may change scanFormats again before
        // the provider answers, and a bind is for what was asked of it.
        val formats = scanFormats
        appContext = context.applicationContext
        val mine = ++generation
        val future = ProcessCameraProvider.getInstance(context)
        future.addListener({
            if (mine != generation) return@addListener
            val cameraProvider = try {
                future.get()
            } catch (e: Exception) {
                Log.w(TAG, "camera provider unavailable", e)
                fail("unavailable", facing)
                return@addListener
            }
            provider = cameraProvider
            val selector = if (facing == "front") CameraSelector.DEFAULT_FRONT_CAMERA else CameraSelector.DEFAULT_BACK_CAMERA
            val hasIt = try {
                cameraProvider.hasCamera(selector)
            } catch (e: Exception) {
                false
            }
            if (!hasIt) {
                fail("unavailable", facing)
                return@addListener
            }
            val view = previewView ?: return@addListener
            unbindUseCases()
            val newPreview = Preview.Builder().build().also { it.surfaceProvider = view.surfaceProvider }
            val newCapture = ImageCapture.Builder()
                // Latency over quality: a shutter that is the app's own
                // button should answer like a button. The cap and re-encode
                // that follow bound the file either way.
                .setCaptureMode(ImageCapture.CAPTURE_MODE_MINIMIZE_LATENCY)
                .setFlashMode(if (flash) ImageCapture.FLASH_MODE_ON else ImageCapture.FLASH_MODE_OFF)
                .build()
            val newAnalysis = if (formats.isNotEmpty()) scannerAnalysis(formats) else null
            var bound: List<UseCase> = listOfNotNull(newPreview, newCapture, newAnalysis)
            captureMissing = ""
            try {
                cameraProvider.bindToLifecycle(owner, selector, *bound.toTypedArray())
            } catch (e: Exception) {
                if (newAnalysis == null) {
                    // Another app holds the camera, or the device cannot
                    // combine the two use cases at any resolution.
                    Log.w(TAG, "cannot bind the camera", e)
                    fail(e.message ?: "unavailable", facing)
                    return@addListener
                }
                // A scanner on a device that cannot run three use cases at
                // once (some LEGACY-level cameras): keep the preview and the
                // scanning, which is what this screen is for, and let Capture
                // say why it cannot.
                Log.w(TAG, "cannot bind capture beside scanning; scanning only", e)
                bound = listOf(newPreview, newAnalysis)
                try {
                    cameraProvider.unbind(newCapture)
                    cameraProvider.bindToLifecycle(owner, selector, *bound.toTypedArray())
                } catch (e2: Exception) {
                    Log.w(TAG, "cannot bind the camera", e2)
                    fail(e2.message ?: "unavailable", facing)
                    return@addListener
                }
                captureMissing = "this camera cannot take a picture while it scans"
            }
            preview = newPreview
            imageCapture = if (bound.contains(newCapture)) newCapture else null
            analysis = newAnalysis
            boundFacing = facing
            boundFormats = formats
            clearFailure()
        }, ContextCompat.getMainExecutor(context))
    }

    fun unbind() {
        generation++
        unbindUseCases()
    }

    private fun unbindUseCases() {
        val p = provider
        val uses = listOfNotNull(preview, imageCapture, analysis)
        if (p != null && uses.isNotEmpty()) p.unbind(*uses.toTypedArray())
        analysis?.clearAnalyzer()
        // The scanner holds a native detector; a new bind builds its own for
        // the formats it is for.
        scanner?.close()
        scanner = null
        preview = null
        imageCapture = null
        analysis = null
        boundFacing = ""
        boundFormats = ""
        captureMissing = ""
        lastSeen.clear()
    }

    /** Releases the analyzer thread; the holder is leaving the tree. */
    fun dispose() {
        unbind()
        analyzerThread?.shutdown()
        analyzerThread = null
    }

    /**
     * The ImageAnalysis use case for a scanner of [formats] (the wire's
     * comma-separated list), with its ML Kit scanner made and wired to it.
     */
    private fun scannerAnalysis(formats: String): ImageAnalysis {
        val codes = formats.split(',').mapNotNull { BARCODE_FORMATS[it] }
        // Never empty in practice (Go sends only names it knows, and every
        // one is in the table), but an empty list would make ML Kit scan for
        // everything, which is the safer reading of a table that fell behind.
        val options = if (codes.isEmpty()) {
            BarcodeScannerOptions.Builder().setBarcodeFormats(Barcode.FORMAT_ALL_FORMATS).build()
        } else {
            BarcodeScannerOptions.Builder().setBarcodeFormats(codes.first(), *codes.drop(1).toIntArray()).build()
        }
        val client = BarcodeScanning.getClient(options)
        scanner = client
        val thread = analyzerThread ?: Executors.newSingleThreadExecutor().also { analyzerThread = it }
        val use = ImageAnalysis.Builder()
            .setBackpressureStrategy(ImageAnalysis.STRATEGY_KEEP_ONLY_LATEST)
            // 720p rather than the 640×480 default: a QR code shown on a
            // laptop screen across a desk is a small part of the frame, and
            // its modules need a few pixels each to be read. Higher costs
            // every frame and buys little; the closest size is taken when
            // the camera has no exact 1280×720.
            .setResolutionSelector(
                ResolutionSelector.Builder()
                    .setResolutionStrategy(
                        ResolutionStrategy(Size(1280, 720), ResolutionStrategy.FALLBACK_RULE_CLOSEST_HIGHER_THEN_LOWER),
                    )
                    .build(),
            )
            .build()
        val main = appContext?.let { ContextCompat.getMainExecutor(it) }
        use.setAnalyzer(thread) { frame -> analyze(frame, client, main) }
        return use
    }

    /**
     * One frame through ML Kit. The frame is closed only when ML Kit has
     * answered, which is what holds the pipeline to one frame in flight.
     */
    @androidx.annotation.OptIn(markerClass = [ExperimentalGetImage::class])
    private fun analyze(frame: ImageProxy, client: BarcodeScanner, main: java.util.concurrent.Executor?) {
        val media = frame.image
        if (media == null || main == null) {
            frame.close()
            return
        }
        val input = InputImage.fromMediaImage(media, frame.imageInfo.rotationDegrees)
        client.process(input)
            .addOnSuccessListener(main) { found -> reportCodes(found, client) }
            // A frame ML Kit cannot read is not news: the next one follows in
            // a few milliseconds. Logged quietly for a developer chasing a
            // scanner that never fires.
            .addOnFailureListener(main) { e -> Log.d(TAG, "barcode frame failed", e) }
            .addOnCompleteListener { frame.close() }
    }

    /**
     * Sends each newly seen code to Go: "format\ntext", which core decodes
     * (core/barcode.go). A code still in view is not sent again; one that
     * has been gone for BARCODE_QUIET_MS is sent as new.
     */
    private fun reportCodes(found: List<Barcode>, client: BarcodeScanner) {
        // A frame from a scanner since replaced (a rebind while ML Kit was
        // working) is dropped: its formats may not be the ones asked for now.
        if (client !== scanner) return
        val cb = barcodeCallback
        val now = SystemClock.elapsedRealtime()
        for (code in found) {
            val format = BARCODE_NAMES[code.format] ?: continue
            val text = code.rawValue ?: code.displayValue ?: continue
            if (text.isEmpty()) continue
            val key = format + "\n" + text
            val previous = lastSeen[key]
            lastSeen[key] = now
            if (previous != null && now - previous <= BARCODE_QUIET_MS) continue
            if (cb.isNotEmpty()) report?.invoke(cb, key)
        }
        // Forget codes long gone, so a scanner left running all day keeps a
        // map the size of what is in view, not of everything it ever saw.
        lastSeen.entries.removeAll { now - it.value > BARCODE_QUIET_MS * 10 }
    }

    fun capture(file: File, onSaved: (File) -> Unit, onFailed: (String, String) -> Unit) {
        val ic = imageCapture
        val context = appContext
        if (ic == null && captureMissing.isNotEmpty() && boundFacing.isNotEmpty()) {
            onFailed("failed", captureMissing)
            return
        }
        if (ic == null || context == null || boundFacing.isEmpty()) {
            when (failed) {
                "denied", "unavailable" -> onFailed(failed, "")
                "" -> onFailed("failed", "the camera is not running")
                else -> onFailed("failed", failed)
            }
            return
        }
        // The rotation the picture is taken at, so the EXIF tag CameraX
        // writes makes it upright as the person is holding the phone now.
        previewView?.display?.rotation?.let { ic.targetRotation = it }
        file.parentFile?.mkdirs()
        ic.takePicture(
            ImageCapture.OutputFileOptions.Builder(file).build(),
            ContextCompat.getMainExecutor(context),
            object : ImageCapture.OnImageSavedCallback {
                override fun onImageSaved(output: ImageCapture.OutputFileResults) = onSaved(file)
                override fun onError(exception: ImageCaptureException) {
                    file.delete()
                    onFailed("failed", exception.message ?: "the picture could not be taken")
                }
            },
        )
    }

    companion object {
        private const val TAG = "GrMobCamera"

        /** core.BarcodeQuietMs: how long a code is out of view before it is reported again. */
        const val BARCODE_QUIET_MS = 1000L

        /**
         * core.BarcodeFormats' names → ML Kit's format constants. Every name
         * in Go's list is here; mobile/verify holds the two together.
         */
        val BARCODE_FORMATS = mapOf(
            "qr" to Barcode.FORMAT_QR_CODE,
            "aztec" to Barcode.FORMAT_AZTEC,
            "datamatrix" to Barcode.FORMAT_DATA_MATRIX,
            "pdf417" to Barcode.FORMAT_PDF417,
            "ean13" to Barcode.FORMAT_EAN_13,
            "ean8" to Barcode.FORMAT_EAN_8,
            "upca" to Barcode.FORMAT_UPC_A,
            "upce" to Barcode.FORMAT_UPC_E,
            "code128" to Barcode.FORMAT_CODE_128,
            "code39" to Barcode.FORMAT_CODE_39,
            "code93" to Barcode.FORMAT_CODE_93,
            "itf" to Barcode.FORMAT_ITF,
            "codabar" to Barcode.FORMAT_CODABAR,
        )

        /** The reverse, for naming what ML Kit found. */
        private val BARCODE_NAMES = BARCODE_FORMATS.entries.associate { (name, code) -> code to name }
    }
}

/**
 * The preview surface for one CameraView node, filling [modifier]'s box. The
 * node's overlay is not drawn here; Renderer.kt draws it after this, on top.
 */
@Composable
internal fun GrMobCameraPreview(node: GrMobNode, modifier: Modifier) {
    val runtime = LocalGrMobRuntime.current
    val context = LocalContext.current
    val owner = LocalLifecycleOwner.current
    val holder = remember { GrMobCameraHolder() }

    // Missing means true: Go always sends it, and a hand-built node with no
    // flag is a camera someone wants running.
    val active = node.props["active"] as? Boolean ?: true
    val facing = if (node.stringProp("facing") == "front") "front" else "rear"
    val cameraId = node.stringProp("cameraId")
    // Re-read every composition: callback ids are positional, so last pass's
    // id may belong to another node now.
    holder.errorCallback = node.stringProp("onCameraError")
    holder.report = { cb, value -> runtime.textChanged(cb, value) }
    holder.flash = node.boolProp("flash")
    holder.barcodeCallback = node.stringProp("onBarcode")
    // Read into a local too: it keys the bind effect below, so turning
    // scanning on, off, or to other formats rebinds the use cases.
    val barcodes = node.stringProp("barcodes")
    holder.scanFormats = barcodes

    var granted by remember {
        mutableStateOf(ContextCompat.checkSelfPermission(context, Manifest.permission.CAMERA) == PackageManager.PERMISSION_GRANTED)
    }
    // Asked at most once per appearance of the view: a refusal is final for
    // this screen, and the app hears it as "denied".
    var asked by remember { mutableStateOf(false) }
    val ask = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { ok ->
        granted = ok
        if (!ok) holder.fail("denied", facing)
    }

    DisposableEffect(cameraId) {
        if (cameraId.isNotEmpty()) GrMobCameras.register(cameraId, holder)
        onDispose { if (cameraId.isNotEmpty()) GrMobCameras.unregister(cameraId, holder) }
    }

    AndroidView(
        modifier = modifier,
        factory = { ctx ->
            PreviewView(ctx).apply {
                // COMPATIBLE is a TextureView: it composes with the overlay
                // drawn over it and with the box's clip and corners, which a
                // SurfaceView (PERFORMANCE) punches through.
                implementationMode = PreviewView.ImplementationMode.COMPATIBLE
                scaleType = PreviewView.ScaleType.FILL_CENTER
                holder.previewView = this
            }
        },
    )

    LaunchedEffect(active, granted, facing, barcodes) {
        if (!active) {
            holder.unbind()
            // Off and on again is how an app retries.
            holder.clearFailure()
            asked = false
            return@LaunchedEffect
        }
        if (!granted) {
            if (!asked) {
                asked = true
                ask.launch(Manifest.permission.CAMERA)
            }
            return@LaunchedEffect
        }
        holder.bind(context, owner, facing)
    }

    DisposableEffect(Unit) {
        onDispose {
            holder.dispose()
            holder.previewView = null
        }
    }
}
