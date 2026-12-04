package com.grmob.runtime

import android.Manifest
import android.content.Context
import android.content.pm.PackageManager
import android.util.Log
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.camera.core.CameraSelector
import androidx.camera.core.ImageCapture
import androidx.camera.core.ImageCaptureException
import androidx.camera.core.Preview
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
import java.io.File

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
        if (boundFacing == facing) return
        if (failed.isNotEmpty() && failedFacing == facing) return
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
            try {
                cameraProvider.bindToLifecycle(owner, selector, newPreview, newCapture)
            } catch (e: Exception) {
                // Another app holds the camera, or the device cannot combine
                // the two use cases at any resolution.
                Log.w(TAG, "cannot bind the camera", e)
                fail(e.message ?: "unavailable", facing)
                return@addListener
            }
            preview = newPreview
            imageCapture = newCapture
            boundFacing = facing
            clearFailure()
        }, ContextCompat.getMainExecutor(context))
    }

    fun unbind() {
        generation++
        unbindUseCases()
    }

    private fun unbindUseCases() {
        val p = provider
        val uses = listOfNotNull(preview, imageCapture)
        if (p != null && uses.isNotEmpty()) p.unbind(*uses.toTypedArray())
        preview = null
        imageCapture = null
        boundFacing = ""
    }

    fun capture(file: File, onSaved: (File) -> Unit, onFailed: (String, String) -> Unit) {
        val ic = imageCapture
        val context = appContext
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

    LaunchedEffect(active, granted, facing) {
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
            holder.unbind()
            holder.previewView = null
        }
    }
}
