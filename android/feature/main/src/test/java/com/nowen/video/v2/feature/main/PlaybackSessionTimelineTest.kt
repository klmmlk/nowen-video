package com.nowen.video.v2.feature.main

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class PlaybackSessionTimelineTest {
    @Test
    fun generationRelativePositionMapsToAbsoluteMediaTimeline() {
        assertEquals(
            3_615_000L,
            absolutePlaybackPositionMs(
                offsetManaged = true,
                offsetMs = 3_600_000L,
                relativePositionMs = 15_000L,
            ),
        )
    }

    @Test
    fun legacyPlaybackKeepsOriginalPosition() {
        assertEquals(
            15_000L,
            absolutePlaybackPositionMs(
                offsetManaged = false,
                offsetMs = 3_600_000L,
                relativePositionMs = 15_000L,
            ),
        )
    }

    @Test
    fun absoluteTargetConvertsBackToGenerationRelativePosition() {
        assertEquals(
            25_000L,
            relativePlaybackPositionMs(
                offsetManaged = true,
                offsetMs = 3_600_000L,
                absolutePositionMs = 3_625_000L,
            ),
        )
    }

    @Test
    fun targetsAreClampedToMediaDuration() {
        assertEquals(7_200_000L, clampPlaybackTargetMs(9_000_000L, 7_200_000L))
        assertEquals(0L, clampPlaybackTargetMs(-1_000L, 7_200_000L))
    }

    @Test
    fun remuxMethodsRequireRestartSeek() {
        assertTrue(isRestartSeekMethod("remux"))
        assertTrue(isRestartSeekMethod("smart_remux"))
        assertTrue(isRestartSeekMethod("REMUX"))
        assertFalse(isRestartSeekMethod("direct"))
        assertFalse(isRestartSeekMethod("transcode"))
        assertFalse(isRestartSeekMethod(""))
    }

    @Test
    fun startOffsetIsAppendedToBareUrl() {
        assertEquals(
            "/api/stream/m1/remux?start=90.500",
            streamStartOffsetUrl("/api/stream/m1/remux", 90_500L),
        )
    }

    @Test
    fun startOffsetKeepsExistingQueryParameters() {
        val input = "/api/stream/m1/remux?sig=" + "abc"
        val expected = "/api/stream/m1/remux?sig=" + "abc" + "&start=600.000"
        assertEquals(expected, streamStartOffsetUrl(input, 600_000L))
    }

    @Test
    fun startOffsetReplacesPreviousStartParameter() {
        val input = "http://host:8080/api/stream/m1/remux?start=10.000&sig=" + "abc"
        val expected = "http://host:8080/api/stream/m1/remux?sig=" + "abc" + "&start=42.000"
        assertEquals(expected, streamStartOffsetUrl(input, 42_000L))
    }

    @Test
    fun startOffsetPreservesFragment() {
        assertEquals(
            "/api/stream/m1/remux?start=5.000#t",
            streamStartOffsetUrl("/api/stream/m1/remux#t", 5_000L),
        )
    }

    @Test
    fun startOffsetClampsNegativePosition() {
        assertEquals(
            "/api/stream/m1/remux?start=0.000",
            streamStartOffsetUrl("/api/stream/m1/remux", -5_000L),
        )
    }
}
