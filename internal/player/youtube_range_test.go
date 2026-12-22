package player

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"
)

type rangeRoundTripper func(*http.Request) (*http.Response, error)

func (f rangeRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestYouTubeRangeReaderUsesSmallBoundedRequests(t *testing.T) {
	data := bytes.Repeat([]byte("raagnix-audio"), 190000)
	var ranges []string
	client := &http.Client{Transport: rangeRoundTripper(func(req *http.Request) (*http.Response, error) {
		value := req.Header.Get("Range")
		if value == "" {
			return nil, fmt.Errorf("request has no Range header")
		}
		var start, end int64
		if _, err := fmt.Sscanf(value, "bytes=%d-%d", &start, &end); err != nil {
			return nil, err
		}
		if end-start+1 > youtubeRangeBytes {
			return nil, fmt.Errorf("range too large: %s", value)
		}
		if start >= int64(len(data)) {
			return nil, fmt.Errorf("unexpected range start: %d", start)
		}
		end = min(end, int64(len(data))-1)
		ranges = append(ranges, value)
		body := append([]byte(nil), data[start:end+1]...)
		return &http.Response{
			StatusCode: http.StatusPartialContent,
			Header:     http.Header{"Content-Range": []string{fmt.Sprintf("bytes %d-%d/%d", start, end, len(data))}},
			Body:       io.NopCloser(bytes.NewReader(body)), ContentLength: int64(len(body)),
		}, nil
	})}
	reader := newYouTubeRangeReader(context.Background(), "https://rr3.googlevideo.com/videoplayback")
	reader.client = client
	got, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, data) {
		t.Fatalf("read %d bytes, want %d", len(got), len(data))
	}
	if len(ranges) < 2 || ranges[0] != "bytes=0-1048575" || ranges[1] != "bytes=1048576-2097151" {
		t.Fatalf("range requests = %v", ranges)
	}
}

func TestPipeStreamArgumentsKeepSeekAndDecodeOptions(t *testing.T) {
	args := streamPipeArgs(90*time.Second, 1.25)
	input := slicesIndex(args, "pipe:0")
	seek := slicesIndex(args, "-ss")
	if input < 0 || seek <= input || args[seek+1] != "90.000" {
		t.Fatalf("pipe input/seek arguments = %v", args)
	}
	if !containsArg(args, "atempo=1.25") || !containsArg(args, "s16le") || !containsArg(args, "pipe:1") {
		t.Fatalf("pipe output arguments = %v", args)
	}
}

func slicesIndex(args []string, value string) int {
	for i, arg := range args {
		if arg == value {
			return i
		}
	}
	return -1
}

func containsArg(args []string, value string) bool {
	return slicesIndex(args, value) >= 0
}
