package probe

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nowen-video/nowen-video/internal/model"
)

func TestParseFFprobeOutputDoesNotTreatSDRHEVCAsHDR(t *testing.T) {
	record, err := parseFFprobeOutput([]byte(`{
		"streams": [
			{
				"index": 0,
				"codec_type": "video",
				"codec_name": "hevc",
				"width": 3840,
				"height": 2160,
				"pix_fmt": "yuv420p10le",
				"avg_frame_rate": "24000/1001",
				"color_transfer": "bt709",
				"color_primaries": "bt709",
				"color_space": "bt709"
			},
			{
				"index": 1,
				"codec_type": "audio",
				"codec_name": "truehd",
				"channels": 8,
				"channel_layout": "7.1",
				"sample_rate": "48000",
				"tags": {"language": "eng"},
				"disposition": {"default": 1}
			}
		],
		"format": {"format_name": "matroska,webm", "duration": "120.125"}
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if record.HDR {
		t.Fatal("ordinary SDR HEVC must not be classified as HDR")
	}
	if record.FrameRateNum != 24000 || record.FrameRateDen != 1001 || record.GOPSize(2) != 48 {
		t.Fatalf("unexpected frame-rate normalization: %+v", record)
	}
	if record.BitDepth != 10 {
		t.Fatalf("expected 10-bit pixel format, got %d", record.BitDepth)
	}
	if record.DurationMS != 120125 {
		t.Fatalf("unexpected duration: %d", record.DurationMS)
	}
	streams := record.AudioStreams()
	if len(streams) != 1 || streams[0].Codec != "truehd" || streams[0].Channels != 8 || !streams[0].Default {
		t.Fatalf("unexpected audio stream normalization: %+v", streams)
	}
}

func TestParseFFprobeOutputDetectsPQHLGAndMetadataHDR(t *testing.T) {
	cases := []struct {
		name     string
		transfer string
		sideData string
	}{
		{name: "pq", transfer: "smpte2084"},
		{name: "hlg", transfer: "arib-std-b67"},
		{name: "mastering", transfer: "bt709", sideData: `,"side_data_list":[{"side_data_type":"Mastering display metadata"}]`},
		{name: "dolby-vision", transfer: "bt709", sideData: `,"side_data_list":[{"side_data_type":"DOVI configuration record"}]`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			payload := `{"streams":[{"index":0,"codec_type":"video","codec_name":"hevc","width":1920,"height":1080,"pix_fmt":"yuv420p10le","avg_frame_rate":"25/1","color_transfer":"` + tc.transfer + `"` + tc.sideData + `}],"format":{"duration":"1"}}`
			record, err := parseFFprobeOutput([]byte(payload))
			if err != nil {
				t.Fatal(err)
			}
			if !record.HDR {
				t.Fatalf("expected HDR for %s: %+v", tc.name, record)
			}
		})
	}
}

func TestParseFFprobeOutputRequiresVideo(t *testing.T) {
	_, err := parseFFprobeOutput([]byte(`{"streams":[{"codec_type":"audio","codec_name":"aac"}]}`))
	if err == nil || !strings.Contains(err.Error(), "no video stream") {
		t.Fatalf("expected missing-video error, got %v", err)
	}
}

func TestParseFrameRateReducesFraction(t *testing.T) {
	numerator, denominator := parseFrameRate("60000/2002")
	if numerator != 30000 || denominator != 1001 {
		t.Fatalf("fraction not reduced: %d/%d", numerator, denominator)
	}
	if numerator, denominator := parseFrameRate("0/0"); numerator != 0 || denominator != 0 {
		t.Fatalf("invalid rate accepted: %d/%d", numerator, denominator)
	}
}

func TestIdentifySourceRemotePathIsPureAndStable(t *testing.T) {
	resolverCalled := false
	s := &Service{}
	s.SetURLResolver(func(path string) (string, []string, bool) {
		resolverCalled = true
		return "http://openlist:5244/d/media/movie.mkv?sign=abc", []string{"-user_agent", "nowen-video/1.0"}, true
	})
	media := &model.Media{
		ID:        "m1",
		FilePath:  "alist://115/media/movie.mkv",
		FileSize:  4096,
		UpdatedAt: time.Unix(1700000000, 0).UTC(),
	}

	identity, err := s.identifySource(media)
	if err != nil {
		t.Fatal(err)
	}
	if !identity.NeedsResolve {
		t.Fatal("alist:// path must be flagged NeedsResolve")
	}
	if identity.Path != "alist://115/media/movie.mkv" {
		t.Fatalf("identity path must keep the original remote path: %s", identity.Path)
	}
	if resolverCalled {
		t.Fatal("identifySource must stay pure: remote URL resolution belongs to execute()")
	}

	// 指纹必须稳定：直链每次解析都会变，若参与指纹会导致缓存永不命中
	again, err := s.identifySource(media)
	if err != nil {
		t.Fatal(err)
	}
	if again.Fingerprint != identity.Fingerprint {
		t.Fatal("fingerprint must not depend on the resolved URL")
	}
}

func TestIdentifySourceRejectsSTRM(t *testing.T) {
	s := &Service{}

	// .strm 仍然拒绝
	strm := &model.Media{ID: "m2", FilePath: "/media/movie.strm"}
	if _, err := s.identifySource(strm); !errors.Is(err, ErrUnsupportedSource) {
		t.Fatalf("expected ErrUnsupportedSource for strm, got %v", err)
	}
}

func TestIdentifySourceSkipsResolverForLocalAndHTTP(t *testing.T) {
	resolverCalled := false
	s := &Service{}
	s.SetURLResolver(func(path string) (string, []string, bool) {
		resolverCalled = true
		return "http://should-not-be-used", nil, true
	})

	tmp := filepath.Join(t.TempDir(), "movie.mp4")
	if err := os.WriteFile(tmp, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	local, err := s.identifySource(&model.Media{ID: "m1", FilePath: tmp})
	if err != nil {
		t.Fatal(err)
	}
	if local.NeedsResolve {
		t.Fatal("local file must not be flagged NeedsResolve")
	}

	httpMedia := &model.Media{
		ID:        "m2",
		FilePath:  "http://example.com/movie.mp4",
		FileSize:  10,
		UpdatedAt: time.Unix(1700000000, 0).UTC(),
	}
	httpID, err := s.identifySource(httpMedia)
	if err != nil {
		t.Fatal(err)
	}
	if httpID.NeedsResolve {
		t.Fatal("plain HTTP URL must not be flagged NeedsResolve")
	}

	if resolverCalled {
		t.Fatal("resolver must not be called for local files or plain HTTP URLs")
	}
}
