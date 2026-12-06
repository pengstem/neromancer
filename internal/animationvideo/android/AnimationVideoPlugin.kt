package dev.mygo

import android.graphics.Bitmap
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.Paint
import android.graphics.Path
import android.media.Image
import android.media.MediaCodec
import android.media.MediaCodecInfo
import android.media.MediaFormat
import android.media.MediaMuxer
import android.os.SystemClock
import org.json.JSONArray
import org.json.JSONObject
import java.io.File
import java.util.concurrent.atomic.AtomicBoolean
import kotlin.math.hypot
import kotlin.math.min
import kotlin.math.roundToInt

/** Local H.264 export from bounded scene data. No scripts or network calls. */
class AnimationVideoPlugin : MyGoPlugin {
    private val jobs = mutableMapOf<String, AtomicBoolean>()

    override fun call(method: String, args: JSONObject, reply: PluginReply) {
        val dir = File(args.optString("directory"))
        if (method == "cancel") {
            synchronized(jobs) { jobs[dir.path]?.set(true) }
            reply.success(JSONObject())
            return
        }
        if (method != "render") {
            reply.failure(PluginFailure("NoMethod", method))
            return
        }
        val stop = AtomicBoolean(false)
        synchronized(jobs) {
            if (jobs.isNotEmpty()) {
                reply.failure(PluginFailure("Busy", "另一个视频正在制作"))
                return
            }
            jobs[dir.path] = stop
        }
        Thread({
            try {
                val root = PluginHost.context.applicationInfo.dataDir.let { File(it).canonicalFile }
                val work = dir.canonicalFile
                require(work.path.startsWith(root.path + File.separator) && work.name.startsWith("render-"))
                val input = File(work, "lesson.json")
                require(input.length() in 1..262144)
                val lesson = ClipLesson(JSONObject(input.readText()))
                encode(lesson, File(work, "video.mp4"), stop)
                reply.success(JSONObject())
            } catch (e: Exception) {
                reply.failure(PluginFailure("VideoFailed", e.message ?: "没能制作视频"))
            } finally {
                synchronized(jobs) { jobs.remove(dir.path) }
            }
        }, "nero-video-encoder").start()
    }
}

private const val WIDTH = 640
private const val HEIGHT = 360
private const val FPS = 15
private val paper = Color.rgb(250, 247, 242)
private val ink = Color.rgb(48, 42, 36)
private val emptyCell = Color.rgb(232, 223, 212)

private fun encode(lesson: ClipLesson, output: File, stop: AtomicBoolean) {
    val bitmap = Bitmap.createBitmap(WIDTH, HEIGHT, Bitmap.Config.ARGB_8888)
    val canvas = Canvas(bitmap)
    val pixels = IntArray(WIDTH * HEIGHT)
    val codec = MediaCodec.createEncoderByType(MediaFormat.MIMETYPE_VIDEO_AVC)
    var muxer: MediaMuxer? = null
    var started = false
    var track = -1
    val info = MediaCodec.BufferInfo()
    val deadline = SystemClock.elapsedRealtime() + 95_000
    fun checkRunning() { check(!stop.get() && SystemClock.elapsedRealtime() < deadline) { "视频制作已停止或超时" } }
    fun drain(timeout: Long): Boolean {
        var wait = timeout
        while (true) {
            checkRunning()
            val index = codec.dequeueOutputBuffer(info, wait)
            when {
                index == MediaCodec.INFO_TRY_AGAIN_LATER -> return false
                index == MediaCodec.INFO_OUTPUT_FORMAT_CHANGED -> {
                    check(!started)
                    track = muxer!!.addTrack(codec.outputFormat)
                    muxer!!.start()
                    started = true
                }
                index >= 0 -> {
                    if (info.size > 0 && info.flags and MediaCodec.BUFFER_FLAG_CODEC_CONFIG == 0) {
                        val bytes = codec.getOutputBuffer(index) ?: error("视频编码器没有返回画面")
                        bytes.position(info.offset)
                        bytes.limit(info.offset + info.size)
                        muxer!!.writeSampleData(track, bytes, info)
                    }
                    val done = info.flags and MediaCodec.BUFFER_FLAG_END_OF_STREAM != 0
                    codec.releaseOutputBuffer(index, false)
                    if (done) return true
                }
            }
            wait = 0L
        }
    }
    try {
        muxer = MediaMuxer(output.path, MediaMuxer.OutputFormat.MUXER_OUTPUT_MPEG_4)
        val format = MediaFormat.createVideoFormat(MediaFormat.MIMETYPE_VIDEO_AVC, WIDTH, HEIGHT).apply {
            setInteger(MediaFormat.KEY_COLOR_FORMAT, MediaCodecInfo.CodecCapabilities.COLOR_FormatYUV420Flexible)
            setInteger(MediaFormat.KEY_BIT_RATE, 920_000)
            setInteger(MediaFormat.KEY_FRAME_RATE, FPS)
            setInteger(MediaFormat.KEY_I_FRAME_INTERVAL, 1)
        }
        codec.configure(format, null, null, MediaCodec.CONFIGURE_FLAG_ENCODE)
        codec.start()
        val total = (lesson.duration * FPS / 1000.0).roundToInt().coerceAtLeast(1)
        for (n in 0..total) {
            checkRunning()
            var index = codec.dequeueInputBuffer(15_000)
            while (index < 0) {
                drain(0)
                checkRunning()
                index = codec.dequeueInputBuffer(15_000)
            }
            val pts = n * 1_000_000L / FPS
            if (n == total) {
                codec.queueInputBuffer(index, 0, 0, pts, MediaCodec.BUFFER_FLAG_END_OF_STREAM)
            } else {
                lesson.draw(canvas, (pts / 1000).toInt())
                bitmap.getPixels(pixels, 0, WIDTH, 0, 0, WIDTH, HEIGHT)
                val image = codec.getInputImage(index) ?: error("这台手机的编码器不支持离线画面")
                writeYuv(image, pixels)
                codec.queueInputBuffer(index, 0, WIDTH * HEIGHT * 3 / 2, pts, 0)
                drain(0)
            }
        }
        while (!drain(30_000)) checkRunning()
        check(started) { "没有生成可播放的视频" }
        muxer!!.stop()
        started = false
    } finally {
        runCatching { codec.stop() }
        codec.release()
        if (started) runCatching { muxer?.stop() }
        muxer?.release()
        bitmap.recycle()
    }
}

private fun writeYuv(img: Image, pixels: IntArray) {
    val y = img.planes[0]
    val u = img.planes[1]
    val v = img.planes[2]
    val yb = y.buffer
    val ub = u.buffer
    val vb = v.buffer
    val y0 = yb.position()
    val u0 = ub.position()
    val v0 = vb.position()
    for (row in 0 until HEIGHT) {
        val yy = y0 + row * y.rowStride
        val uu = u0 + (row / 2) * u.rowStride
        val vv = v0 + (row / 2) * v.rowStride
        for (x in 0 until WIDTH) {
            val c = pixels[row * WIDTH + x]
            val r = c shr 16 and 255
            val g = c shr 8 and 255
            val b = c and 255
            yb.put(yy + x * y.pixelStride, (((66*r + 129*g + 25*b + 128) shr 8) + 16).toByte())
            if (row % 2 == 0 && x % 2 == 0) {
                ub.put(uu + (x / 2) * u.pixelStride, (((-38*r - 74*g + 112*b + 128) shr 8) + 128).toByte())
                vb.put(vv + (x / 2) * v.pixelStride, (((112*r - 94*g - 18*b + 128) shr 8) + 128).toByte())
            }
        }
    }
}

private data class Mark(
    val id: String, val kind: String, val color: Int, val x: Float, val y: Float,
    val w: Float, val h: Float, val label: String, val tx: Float, val ty: Float,
    val rows: Int, val cols: Int, val lit: Set<Int>
)
private data class ClipFrame(val caption: String, val hold: Int, val objects: List<Mark>, val legacy: JSONObject?)

private class ClipLesson(data: JSONObject) {
    private val board = data.optJSONObject("storyboard")
    private val title = (board ?: data).getString("title")
    private val brush = Paint(Paint.ANTI_ALIAS_FLAG).apply { textAlign = Paint.Align.CENTER }
    private val frames = readFrames(data)
    private val motion = if (board == null) 0 else data.optInt("transition_ms", 400).coerceIn(100, 600)
    val duration = frames.sumOf { it.hold } + (frames.size - 1) * motion

    private fun readFrames(data: JSONObject): List<ClipFrame> {
        val rows = (board ?: data).getJSONArray("frames")
        require(rows.length() in 1..32)
        val pal = data.optJSONObject("palette")
        return (0 until rows.length()).map { i ->
            val row = rows.getJSONObject(i)
            val items = row.optJSONArray("items") ?: JSONArray()
            val marks = (0 until items.length()).map { j ->
                val e = items.getJSONObject(j)
                val lit = e.optJSONArray("lit") ?: JSONArray()
                fun pos(k: String) = e.optDouble(k, 0.0).toFloat()
                Mark(e.getString("id"), e.getString("kind"), Color.parseColor(pal!!.getString(e.getString("color"))),
                    pos("x"), pos("y"), pos("w"), pos("h"), e.optString("text"), pos("to_x"), pos("to_y"),
                    e.optInt("rows"), e.optInt("cols"), (0 until lit.length()).map { lit.getInt(it) }.toSet())
            }
            ClipFrame(row.getString("caption"), row.optInt("hold_ms", 1000).coerceIn(500, 3000), marks, if (board == null) row else null)
        }
    }

    fun draw(canvas: Canvas, time: Int) {
        var at = time
        var i = 0
        while (i < frames.lastIndex) {
            val span = frames[i].hold + if (i == 0) 0 else motion
            if (at < span) break
            i++
            at -= span
        }
        val current = frames[i]
        canvas.drawColor(paper)
        label(canvas, title, WIDTH / 2f, 26f, 24f, 584f, ink)
        label(canvas, "${i + 1}/${frames.size}  ${current.caption}", WIDTH / 2f, 333f, 18f, 598f, ink)
        if (current.legacy != null) {
            legacy(canvas, current.legacy)
            return
        }
        val raw = if (i == 0) 1f else (at.toFloat() / motion).coerceIn(0f, 1f)
        val alpha = raw*raw*(3 - 2*raw)
        if (alpha >= 1) {
            for (mark in current.objects) paintMark(canvas, mark, mark, 1f, 1f)
            return
        }
        val before = frames[i-1].objects.associateBy { it.id }
        val after = current.objects.map { it.id }.toSet()
        for ((id, mark) in before) if (id !in after) paintMark(canvas, mark, mark, 1f, 1-alpha)
        for (mark in current.objects) {
            val prev = before[mark.id]
            if (prev == null) paintMark(canvas, mark, mark, 1f, alpha)
            else paintMark(canvas, prev, mark, alpha, 1f)
        }
    }

    private fun label(c: Canvas, value: String, x: Float, y: Float, size: Float, width: Float, color: Int) {
        if (value.isEmpty() || width <= 0) return
        brush.style = Paint.Style.FILL
        brush.color = color
        brush.textSize = size
        val actual = brush.measureText(value)
        if (actual > width) brush.textSize *= width / actual
        c.drawText(value, x, y - (brush.ascent() + brush.descent()) / 2, brush)
    }

    private fun paintMark(c: Canvas, a: Mark, b: Mark, t: Float, alpha: Float) {
        val unit = 4.15f
        fun lerp(a: Float, b: Float) = (a + (b-a)*t) * unit
        val x = (WIDTH - 100*unit)/2 + lerp(a.x,b.x)
        val y = 49f + lerp(a.y,b.y)
        val w = lerp(a.w,b.w)
        val h = lerp(a.h,b.h)
        val color = mix(a.color,b.color,t,alpha)
        brush.color = color
        brush.style = Paint.Style.FILL
        when (b.kind) {
            "arrow" -> {
                val tx = (WIDTH - 100*unit)/2 + lerp(a.tx,b.tx)
                val ty = 49f + lerp(a.ty,b.ty)
                val len = hypot(tx-x,ty-y)
                if (len < 1) return
                val dx = (tx-x)/len; val dy = (ty-y)/len
                val head = min(12f,len*.34f)
                val bx = tx - dx*head; val by = ty - dy*head
                brush.strokeWidth = 2.4f
                c.drawLine(x,y,bx,by,brush)
                val tip = Path().apply { moveTo(tx,ty); lineTo(bx-dy*head/2,by+dx*head/2); lineTo(bx+dy*head/2,by-dx*head/2); close() }
                c.drawPath(tip,brush)
            }
            "grid" -> {
                val cw = w/b.cols; val ch = h/b.rows; val gap = min(cw,ch)*.1f
                for (i in 0 until b.rows*b.cols) {
                    val v = (if (i in a.lit) 1-t else 0f) + (if (i in b.lit) t else 0f)
                    brush.color = mix(emptyCell,color,v,alpha)
                    val left = x - w/2 + i%b.cols*cw + gap/2
                    val top = y - h/2 + i/b.cols*ch + gap/2
                    c.drawRoundRect(left,top,left+cw-gap,top+ch-gap,gap/2,gap/2,brush)
                }
            }
            "text", "circle", "box" -> {
                if (b.kind == "circle") c.drawCircle(x,y,w/2,brush)
                if (b.kind == "box") { val r = min(w,h)*.12f; c.drawRoundRect(x-w/2,y-h/2,x+w/2,y+h/2,r,r,brush) }
                label(c, if (t < .5f) a.label else b.label, x,y,min(21f,h*.55f),w*.8f,if (b.kind == "text") color else mix(Color.WHITE,Color.WHITE,1f,alpha))
            }
        }
    }

    private fun legacy(c: Canvas, frame: JSONObject) {
        val grid = frame.optInt("grid")
        if (grid > 0) {
            val on = frame.optJSONArray("on") ?: JSONArray()
            val lit = (0 until on.length()).map { on.getInt(it) }.toSet()
            val cell = min(42f,214f/grid)
            for (i in 0 until grid*grid) {
                val x = WIDTH/2f - cell*grid/2 + (i % grid)*cell
                val y = 170f - cell*grid/2 + (i / grid)*cell
                brush.color = if (i in lit) (if (frame.optBoolean("amber")) 0xff94601c.toInt() else 0xff315a90.toInt()) else emptyCell
                c.drawRoundRect(x,y,x+cell-4,y+cell-4,4f,4f,brush)
            }
        } else {
            listOf("path", "left").forEachIndexed { i, key ->
                val row = frame.optJSONArray(key) ?: JSONArray()
                val y = 135f + i*74
                label(c,if (i == 0) "已选" else "还在旁边",145f,y,18f,100f,ink)
                for (j in 0 until row.length()) {
                    val x = 225f + j * 57
                    brush.color = if (i == 0) 0xff315a90.toInt() else 0xff565d67.toInt()
                    c.drawRoundRect(x-22,y-18,x+22,y+18,8f,8f,brush)
                    label(c,row.getString(j),x,y,18f,37f,Color.WHITE)
                }
            }
        }
    }
}

private fun mix(a: Int, b: Int, t: Float, alpha: Float): Int {
    fun channel(shift: Int): Int { val x = (a shr shift) and 255; val y = (b shr shift) and 255; return (x+(y-x)*t).roundToInt() }
    return Color.argb((alpha*255).roundToInt(),channel(16),channel(8),channel(0))
}
