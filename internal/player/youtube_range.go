package player

import (
	"context"
	"fmt"
	"io"
	"net/http"
)

const youtubeRangeBytes int64 = 1 << 20

// youtubeRangeReader gives FFmpeg a sequential byte stream while fetching
// bounded ranges from Googlevideo. Some CDN routes reject FFmpeg's unbounded
// GET with 403, and FFmpeg versions commonly shipped by Linux distributions
// do not expose an option to cap the request size.
type youtubeRangeReader struct {
	ctx    context.Context
	url    string
	client *http.Client
	body   io.ReadCloser
	offset int64
	total  int64
	end    int64
	full   bool
}

func newYouTubeRangeReader(ctx context.Context, rawURL string) *youtubeRangeReader {
	return &youtubeRangeReader{
		ctx: ctx, url: rawURL, client: &http.Client{Timeout: httpReadTimeout}, total: -1, end: -1,
	}
}

func (r *youtubeRangeReader) Read(p []byte) (int, error) {
	for {
		if r.body == nil {
			if r.full || (r.total >= 0 && r.offset >= r.total) {
				return 0, io.EOF
			}
			if err := r.openRange(); err != nil {
				return 0, err
			}
		}
		n, err := r.body.Read(p)
		r.offset += int64(n)
		if err == io.EOF {
			_ = r.body.Close()
			r.body = nil
			if r.full && r.total >= 0 && r.offset < r.total {
				r.full = false
			}
			if n > 0 {
				return n, nil
			}
			continue
		}
		return n, err
	}
}

func (r *youtubeRangeReader) openRange() error {
	end := r.offset + youtubeRangeBytes - 1
	if r.total >= 0 && end >= r.total {
		end = r.total - 1
	}
	req, err := http.NewRequestWithContext(r.ctx, http.MethodGet, r.url, nil)
	if err != nil {
		return fmt.Errorf("player: prepare YouTube audio range: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", r.offset, end))
	resp, err := r.client.Do(req)
	if err != nil {
		return fmt.Errorf("player: request YouTube audio range: %w", err)
	}
	switch {
	case resp.StatusCode == http.StatusPartialContent:
		var first, last, total int64
		if _, err := fmt.Sscanf(resp.Header.Get("Content-Range"), "bytes %d-%d/%d", &first, &last, &total); err != nil || first != r.offset || last < first {
			_ = resp.Body.Close()
			return fmt.Errorf("player: unexpected YouTube audio range %q", resp.Header.Get("Content-Range"))
		}
		r.total, r.end, r.body = total, last, resp.Body
	case resp.StatusCode == http.StatusOK && r.offset == 0:
		r.full, r.body = true, resp.Body
		if resp.ContentLength >= 0 {
			r.total = resp.ContentLength
		}
	default:
		_ = resp.Body.Close()
		return fmt.Errorf("player: YouTube audio range returned %s", resp.Status)
	}
	return nil
}
