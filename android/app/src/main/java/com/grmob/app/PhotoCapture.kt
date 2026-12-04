package com.grmob.app

import android.Manifest
import android.app.Activity
import android.content.ActivityNotFoundException
import android.content.ClipData
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.graphics.Bitmap
import android.graphics.BitmapFactory
import android.graphics.Matrix
import android.media.ExifInterface
import android.net.Uri
import android.provider.MediaStore
import android.util.Log
import androidx.activity.ComponentActivity
import androidx.activity.result.ActivityResultLauncher
import androidx.activity.result.contract.ActivityResultContract
import androidx.activity.result.contract.ActivityResultContracts
import androidx.core.content.ContextCompat
import androidx.core.content.FileProvider
import com.grmob.runtime.GrMobCameras
import org.json.JSONObject
import java.io.File
import java.io.FileOutputStream
import java.util.concurrent.Executors

/**
 * The Android half of core.TakePhoto (core/photo.go): the system camera app,
 * reached through ACTION_IMAGE_CAPTURE.
 *
 *   core.TakePhoto ──▶ "photo" {id, facing, maxSize}
 *                       │
 *                       ├─ no camera on the device ────────────────▶ unavailable
 *                       ├─ another request still in the camera ─────▶ failed "busy"
 *                       ├─ CAMERA declared and not granted ─▶ permission dialog
 *                       │                                    └─ refused ─▶ denied
 *                       ▼
 *                  camera app writes the JPEG into our FileProvider URI
 *                       │   backed out ───────────────────────────▶ cancelled
 *                       ▼
 *                  worker thread: read EXIF + bounds, scale/rotate if maxSize
 *                       ▼
 *                  ◀── host event "photo" {id, status: taken, src, path, mime, width, height}
 *
 * # Why the camera app and not CameraX
 *
 * TakePhoto promises the platform's own camera screen (see core/photo.go), and
 * on Android that is whatever camera app the person uses: an intent costs the
 * app no camera library, no preview surface and no lifecycle binding, and it
 * gets the vendor's full camera (HDR, night mode, zoom) for free.
 *
 * # Why the permission is asked for here
 *
 * ACTION_IMAGE_CAPTURE needs no permission of its own — except that, from API
 * 23, an app which *declares* CAMERA in its manifest and has not been granted
 * it gets a SecurityException when it starts the intent. grmob's shell
 * declares CAMERA (for permission.Camera and CameraView), so the shell has to
 * ask first. An app built from it without the declaration skips straight to
 * the camera, which is what [Permissions.declared] decides.
 *
 * # Where the picture goes
 *
 * cacheDir/grmob-photos/, shared with the camera app through a FileProvider
 * (authority "<applicationId>.grmob.photos", res/xml/grmob_photo_paths.xml)
 * and granted to it for this one intent. Not external storage and not the
 * gallery: the picture is the app's until the app decides otherwise, and the
 * cache is where Android expects an app's re-creatable files. Files are never
 * pruned here, because a Path the app is still holding must not vanish under
 * it; the system clears the cache under storage pressure, as core/photo.go
 * documents.
 *
 * # Rotation and process death
 *
 * The launchers are registered per Activity (see [attach]) and the request in
 * flight is kept here, on the process, so a rotation while the camera is in
 * front delivers the result to the new Activity's launcher and still finds
 * [pending]. Process death cannot be survived — the Go caller is gone with the
 * process — so a result that arrives to a process with nothing pending is
 * logged and dropped (see core/photo.go). Its file stays in the cache: the new
 * process does not know its name (the camera result carries none), and it
 * cannot tell it from a picture the app kept with MaxSize 0, so it is left for
 * the system's cache clearing rather than guessed at.
 *
 * Every entry point runs on the main thread: [SystemEvents] posts events
 * there, and activity results are delivered there. The image work alone moves
 * to [worker], and replies from it, which [GrMobRuntime.hostEvent] allows from
 * any thread.
 */
object PhotoCapture {
    private const val TAG = "GrMobPhoto"

    /** The directory under cacheDir, matching res/xml/grmob_photo_paths.xml. */
    private const val DIR = "grmob-photos"

    /** JPEG quality for a picture this file re-encodes (only when scaled). */
    private const val JPEG_QUALITY = 90

    /** The Activity to launch from; null between a destroy and the next create. */
    private var activity: ComponentActivity? = null
    private var permissionLauncher: ActivityResultLauncher<String>? = null
    private var captureLauncher: ActivityResultLauncher<CaptureRequest>? = null
    private var report: ((String, String) -> Unit)? = null

    /**
     * The application context, kept past the Activity so a live capture
     * arriving between a destroy and the next create can still name the cache
     * directory (it is then answered by GrMobCameras, which has no preview).
     */
    private var appContext: Context? = null

    /**
     * One worker for decoding, scaling and writing pictures. Single-threaded
     * because two pictures are never in flight at once (a second request is
     * "busy"), and so that a full-size decode cannot run twice in parallel on
     * a low-memory phone.
     */
    private val worker = Executors.newSingleThreadExecutor { r -> Thread(r, "grmob-photo") }

    /** The request whose camera (or permission dialog) is showing. */
    private class Pending(val id: String, val front: Boolean, val maxSize: Int) {
        /** The file handed to the camera app; set when the camera is launched. */
        var file: File? = null
    }

    private var pending: Pending? = null

    /**
     * What the capture launcher is handed: the URI the camera app writes to,
     * and which camera to ask it for.
     */
    class CaptureRequest(val output: Uri, val front: Boolean)

    /**
     * ACTION_IMAGE_CAPTURE with EXTRA_OUTPUT. AndroidX's own TakePicture
     * contract takes only the Uri, and the front camera is asked for through
     * extras, so this is that contract plus the extras.
     */
    private class Capture : ActivityResultContract<CaptureRequest, Boolean>() {
        override fun createIntent(context: Context, input: CaptureRequest): Intent =
            Intent(MediaStore.ACTION_IMAGE_CAPTURE).apply {
                putExtra(MediaStore.EXTRA_OUTPUT, input.output)
                // The write grant rides on the ClipData. The framework adds
                // it itself for EXTRA_OUTPUT on most releases; doing it here
                // as well is what TakePicture does and costs nothing.
                clipData = ClipData.newRawUri("", input.output)
                addFlags(Intent.FLAG_GRANT_WRITE_URI_PERMISSION or Intent.FLAG_GRANT_READ_URI_PERMISSION)
                if (input.front) {
                    // No standard extra exists. These three are the ones the
                    // AOSP camera, Google Camera and most vendor cameras read
                    // between them; an app that reads none opens with its own
                    // last choice, which TakePhoto documents as a hint.
                    putExtra("android.intent.extras.CAMERA_FACING", 1)
                    putExtra("android.intent.extras.LENS_FACING_FRONT", 1)
                    putExtra("android.intent.extra.USE_FRONT_CAMERA", true)
                }
            }

        override fun parseResult(resultCode: Int, intent: Intent?): Boolean =
            resultCode == Activity.RESULT_OK
    }

    /**
     * Registers this Activity's launchers. From [ComponentActivity.onCreate],
     * for the reason [Permissions.attach] gives: registerForActivityResult
     * throws once the Activity is STARTED, and a recreated Activity must
     * register again under the same keys to receive a result in flight.
     */
    fun attach(host: ComponentActivity, report: (String, String) -> Unit) {
        activity = host
        appContext = host.applicationContext
        this.report = report
        permissionLauncher = host.registerForActivityResult(
            ActivityResultContracts.RequestPermission(),
        ) { granted ->
            val p = pending ?: return@registerForActivityResult
            if (granted) launchCamera(p) else finish(p, reply("denied"))
        }
        captureLauncher = host.registerForActivityResult(Capture()) { ok -> onCaptured(ok) }
    }

    /** Lets go of [host], from its onDestroy; [pending] is kept (see the class doc). */
    fun detach(host: ComponentActivity) {
        if (activity !== host) return
        activity = null
        permissionLauncher = null
        captureLauncher = null
    }

    fun handle(data: JSONObject) {
        val id = data.optString("id")
        if (id.isEmpty()) return
        // A capture from a live CameraView (CameraRef.Capture) names the
        // view and never opens the camera app, so it is not "busy" behind a
        // system-camera request either.
        val camera = data.optString("camera")
        if (camera.isNotEmpty()) {
            captureLive(id, camera, data.optInt("maxSize", 0).coerceAtLeast(0))
            return
        }
        if (pending != null) {
            // One camera screen at a time. Answered now, and the request
            // already showing is left to finish.
            send(id, reply("failed").put("error", "busy"))
            return
        }
        val host = activity
        if (host == null) {
            Log.w(TAG, "photo requested with no Activity attached; nothing can show the camera")
            send(id, reply("unavailable"))
            return
        }
        if (!host.packageManager.hasSystemFeature(PackageManager.FEATURE_CAMERA_ANY)) {
            send(id, reply("unavailable"))
            return
        }
        val p = Pending(id, data.optString("facing") == "front", data.optInt("maxSize", 0).coerceAtLeast(0))
        pending = p
        val mustAsk = Permissions.declared(host, arrayOf(Manifest.permission.CAMERA)) &&
            ContextCompat.checkSelfPermission(host, Manifest.permission.CAMERA) != PackageManager.PERMISSION_GRANTED
        if (!mustAsk) {
            launchCamera(p)
            return
        }
        val ask = permissionLauncher
        if (ask == null) {
            finish(p, reply("unavailable"))
            return
        }
        // A permission refused for good ("don't ask again") comes straight
        // back false with no dialog, which is "denied": exactly what the app
        // needs to know to offer the settings page.
        ask.launch(Manifest.permission.CAMERA)
    }

    /**
     * A picture from the live preview registered as [camera]
     * (runtime/GrMobCameraView.kt), written into the same directory as the
     * camera app's and finished by the same [prepare], so a Capture and a
     * TakePhoto produce the same kind of file.
     */
    private fun captureLive(id: String, camera: String, maxSize: Int) {
        val context = activity?.applicationContext ?: appContext
        if (context == null) {
            send(id, reply("unavailable"))
            return
        }
        val file = File(File(context.cacheDir, DIR), "photo-${System.currentTimeMillis()}-$id.jpg")
        GrMobCameras.capture(
            camera, file,
            onSaved = { saved ->
                worker.execute {
                    val answer = try {
                        prepare(saved, maxSize)
                    } catch (e: Throwable) {
                        Log.w(TAG, "cannot prepare the captured photo", e)
                        reply("failed").put("error", e.message ?: e.javaClass.simpleName)
                    }
                    send(id, answer)
                }
            },
            onFailed = { status, error ->
                val answer = reply(status)
                if (error.isNotEmpty()) answer.put("error", error)
                send(id, answer)
            },
        )
    }

    private fun launchCamera(p: Pending) {
        val host = activity
        val launch = captureLauncher
        if (host == null || launch == null) {
            finish(p, reply("unavailable"))
            return
        }
        val file = try {
            val dir = File(host.cacheDir, DIR).apply { mkdirs() }
            // The id restarts with every process, so the time keeps a new
            // picture from reusing an old one's name (and an old Path the
            // app still holds from pointing at a different picture).
            File(dir, "photo-${System.currentTimeMillis()}-${p.id}.jpg")
        } catch (e: Exception) {
            finish(p, reply("failed").put("error", "cannot create the photo file: ${e.message}"))
            return
        }
        p.file = file
        val uri = FileProvider.getUriForFile(host, host.packageName + ".grmob.photos", file)
        try {
            launch.launch(CaptureRequest(uri, p.front))
        } catch (e: ActivityNotFoundException) {
            // A device with a camera but no app that takes the intent: some
            // locked-down kiosks and work profiles.
            finish(p, reply("unavailable").put("error", "no camera app"))
        }
    }

    /**
     * The camera app returned. Success is RESULT_OK *and* a non-empty file:
     * the camera writes the file itself, and an app that reports OK having
     * written nothing (a few do, on a permission failure of their own) would
     * otherwise hand Go a src that draws nothing.
     */
    private fun onCaptured(ok: Boolean) {
        val p = pending
        if (p == null) {
            // A result for a request this process never made: the process died
            // while the camera was in front, and the Go caller died with it.
            // The picture's file is left where the camera wrote it; see the
            // class doc. (Seen on the emulator with `am kill` while the camera
            // was in front.)
            Log.i(TAG, "camera result with no request pending (process restarted); discarded")
            return
        }
        val file = p.file
        val written = file != null && file.length() > 0
        when {
            !ok -> {
                file?.delete()
                finish(p, reply("cancelled"))
            }
            !written -> {
                file?.delete()
                finish(p, reply("failed").put("error", "the camera app returned no picture"))
            }
            else -> {
                // Free for the next request now: the camera screen has gone,
                // and only this process's own work remains.
                pending = null
                val maxSize = p.maxSize
                worker.execute {
                    val answer = try {
                        prepare(file!!, maxSize)
                    } catch (e: Throwable) {
                        // OutOfMemoryError included: a full-size decode on a
                        // small phone is the likeliest failure here, and it
                        // must still be answered.
                        Log.w(TAG, "cannot prepare the photo", e)
                        reply("failed").put("error", e.message ?: e.javaClass.simpleName)
                    }
                    send(p.id, answer)
                }
            }
        }
    }

    /**
     * The "taken" reply for the picture at [file]: as written when [maxSize]
     * is 0 or the picture already fits, otherwise scaled so its longer edge is
     * [maxSize], rotated upright and re-encoded (and the original deleted).
     * Width and height are always the upright size. Runs on [worker].
     */
    private fun prepare(file: File, maxSize: Int): JSONObject {
        val orientation = try {
            ExifInterface(file.path).getAttributeInt(ExifInterface.TAG_ORIENTATION, ExifInterface.ORIENTATION_NORMAL)
        } catch (e: Exception) {
            ExifInterface.ORIENTATION_NORMAL
        }
        val bounds = BitmapFactory.Options().apply { inJustDecodeBounds = true }
        BitmapFactory.decodeFile(file.path, bounds)
        if (bounds.outWidth <= 0 || bounds.outHeight <= 0) {
            file.delete()
            return reply("failed").put("error", "the camera app wrote a file that is not an image")
        }
        // The four orientations that turn the picture on its side swap its
        // edges as displayed.
        val sideways = orientation in setOf(
            ExifInterface.ORIENTATION_TRANSPOSE, ExifInterface.ORIENTATION_ROTATE_90,
            ExifInterface.ORIENTATION_TRANSVERSE, ExifInterface.ORIENTATION_ROTATE_270,
        )
        val uprightW = if (sideways) bounds.outHeight else bounds.outWidth
        val uprightH = if (sideways) bounds.outWidth else bounds.outHeight
        val longest = maxOf(uprightW, uprightH)
        if (maxSize <= 0 || longest <= maxSize) {
            return taken(file, uprightW, uprightH)
        }

        // Decode at the largest power-of-two reduction that still leaves at
        // least maxSize on the longer edge, so the precise scale below only
        // ever shrinks, and a 12-megapixel picture is never held whole when a
        // quarter of it would do. 4000 → 1600 decodes at 1/2 (2000 px).
        var sample = 1
        while (longest / (sample * 2) >= maxSize) sample *= 2
        val decoded = BitmapFactory.decodeFile(file.path, BitmapFactory.Options().apply { inSampleSize = sample })
            ?: return reply("failed").put("error", "the picture could not be decoded")

        // EXIF orientation as a matrix (the table every Android image loader
        // uses), followed by the uniform scale to the exact cap. createBitmap
        // works out the translation that keeps the result at the origin.
        val scale = maxSize.toFloat() / maxOf(decoded.width, decoded.height)
        val m = Matrix()
        when (orientation) {
            ExifInterface.ORIENTATION_FLIP_HORIZONTAL -> m.setScale(-1f, 1f)
            ExifInterface.ORIENTATION_ROTATE_180 -> m.setRotate(180f)
            ExifInterface.ORIENTATION_FLIP_VERTICAL -> { m.setRotate(180f); m.postScale(-1f, 1f) }
            ExifInterface.ORIENTATION_TRANSPOSE -> { m.setRotate(90f); m.postScale(-1f, 1f) }
            ExifInterface.ORIENTATION_ROTATE_90 -> m.setRotate(90f)
            ExifInterface.ORIENTATION_TRANSVERSE -> { m.setRotate(-90f); m.postScale(-1f, 1f) }
            ExifInterface.ORIENTATION_ROTATE_270 -> m.setRotate(-90f)
        }
        m.postScale(scale, scale)
        val upright = Bitmap.createBitmap(decoded, 0, 0, decoded.width, decoded.height, m, true)
        if (upright !== decoded) decoded.recycle()

        val out = File(file.parentFile, file.nameWithoutExtension + "-${maxSize}.jpg")
        FileOutputStream(out).use { upright.compress(Bitmap.CompressFormat.JPEG, JPEG_QUALITY, it) }
        val w = upright.width
        val h = upright.height
        upright.recycle()
        file.delete()
        return taken(out, w, h)
    }

    private fun taken(file: File, width: Int, height: Int): JSONObject =
        reply("taken")
            .put("src", Uri.fromFile(file).toString())
            .put("path", file.absolutePath)
            .put("mime", "image/jpeg")
            .put("width", width)
            .put("height", height)

    private fun reply(status: String): JSONObject = JSONObject().put("status", status)

    /** Clears [pending] (if it is still [p]) and answers it. */
    private fun finish(p: Pending, answer: JSONObject) {
        if (pending === p) pending = null
        send(p.id, answer)
    }

    private fun send(id: String, answer: JSONObject) {
        answer.put("id", id)
        report?.invoke("photo", answer.toString())
    }
}
