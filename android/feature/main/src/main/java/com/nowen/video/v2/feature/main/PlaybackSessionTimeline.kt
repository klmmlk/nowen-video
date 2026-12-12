package com.nowen.video.v2.feature.main

/**
 * 时间轴偏移播放：会话转码（HLS generation）与 remux 重连（`?start=`）共用同一套
 * “相对位置 + 偏移 = 绝对位置”的映射，其它直连播放偏移恒为 0。
 */
internal fun absolutePlaybackPositionMs(
    offsetManaged: Boolean,
    offsetMs: Long,
    relativePositionMs: Long,
): Long {
    val relative = relativePositionMs.coerceAtLeast(0L)
    return if (offsetManaged) offsetMs.coerceAtLeast(0L) + relative else relative
}

internal fun relativePlaybackPositionMs(
    offsetManaged: Boolean,
    offsetMs: Long,
    absolutePositionMs: Long,
): Long {
    val absolute = absolutePositionMs.coerceAtLeast(0L)
    return if (offsetManaged) (absolute - offsetMs.coerceAtLeast(0L)).coerceAtLeast(0L) else absolute
}

internal fun clampPlaybackTargetMs(targetMs: Long, durationMs: Long): Long {
    val target = targetMs.coerceAtLeast(0L)
    return if (durationMs > 0L) target.coerceAtMost(durationMs) else target
}

/** remux / smart_remux 源不可跳转，只能带 `?start=` 重连。 */
internal fun isRestartSeekMethod(method: String): Boolean = when (method.lowercase()) {
    "remux", "smart_remux" -> true
    else -> false
}

/**
 * remux 响应是 FFmpeg 边转封装边推送的 fMP4 管道流（`Accept-Ranges: none`，没有索引和
 * 总长度），ExoPlayer 会把它判定为不可跳转，seek 一律被夹回 0。因此这类流只能在目标
 * 位置重新建立连接：服务端 `/api/stream/:id/remux` 支持 `?start=<秒>`。
 *
 * 该函数只做字符串拼接，保留原有查询参数（如 token）与 fragment，并覆盖旧的 start。
 */
internal fun streamStartOffsetUrl(url: String, positionMs: Long): String {
    val trimmed = url.trim()
    if (trimmed.isEmpty()) return url
    val seconds = positionMs.coerceAtLeast(0L).toDouble() / 1_000.0
    val start = java.lang.String.format(java.util.Locale.US, "%.3f", seconds)

    val fragmentIndex = trimmed.indexOf('#')
    val fragment = if (fragmentIndex >= 0) trimmed.substring(fragmentIndex) else ""
    val withoutFragment = if (fragmentIndex >= 0) trimmed.substring(0, fragmentIndex) else trimmed

    val queryIndex = withoutFragment.indexOf('?')
    val base = if (queryIndex >= 0) withoutFragment.substring(0, queryIndex) else withoutFragment
    val query = if (queryIndex >= 0) withoutFragment.substring(queryIndex + 1) else ""
    val kept = query.split('&').filter { it.isNotBlank() && !it.startsWith("start=") }

    val merged = (kept + "start=$start").joinToString("&")
    return "$base?$merged$fragment"
}
