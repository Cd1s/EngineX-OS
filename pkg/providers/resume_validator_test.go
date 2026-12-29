package providers

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/iotest"
)

type resumeValidatorTransport func(*http.Request) (*http.Response, error)

func (f resumeValidatorTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// A proxy can erroneously send 206 for a changed representation. If it
// supplies a contradictory validator, the range must never be spliced in.
// A compliant 206 may omit a repeated validator, so that case remains usable.
func TestMediaResumeRejectsContradictoryValidator(t *testing.T) {
	const modified = "Sun, 06 Nov 1994 08:49:37 GMT"
	for _, tc := range []struct {
		name, header, first, next string
		reject                    bool
	}{
		{"changed etag", "ETag", `"v1"`, `"v2"`, true},
		{"same etag", "ETag", `"v1"`, `"v1"`, false},
		{"omitted etag", "ETag", `"v1"`, "", false},
		{"changed modified", "Last-Modified", modified, "Mon, 07 Nov 1994 08:49:37 GMT", true},
		{"same modified", "Last-Modified", modified, "Sunday, 06-Nov-94 08:49:37 GMT", false},
		{"omitted modified", "Last-Modified", modified, "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://media.invalid/song", nil)
			if err != nil {
				t.Fatal(err)
			}
			calls := 0
			c := &http.Client{Transport: resumeValidatorTransport(func(r *http.Request) (*http.Response, error) {
				calls++
				h := make(http.Header)
				if calls == 1 {
					h.Set(tc.header, tc.first)
					return &http.Response{StatusCode: http.StatusOK, ContentLength: 8, Header: h,
						Body: io.NopCloser(io.MultiReader(strings.NewReader("abc"), iotest.ErrReader(io.ErrUnexpectedEOF)))}, nil
				}
				if calls != 2 || r.Header.Get("Range") != "bytes=3-" || r.Header.Get("If-Range") != tc.first {
					return nil, fmt.Errorf("unexpected retry: %d, %q, %q", calls, r.Header.Get("Range"), r.Header.Get("If-Range"))
				}
				if tc.next != "" {
					h.Set(tc.header, tc.next)
				}
				h.Set("Content-Range", "bytes 3-7/8")
				tail := "defgh"
				if tc.reject {
					tail = "VWXYZ"
				}
				return &http.Response{StatusCode: http.StatusPartialContent, ContentLength: 5, Header: h,
					Body: io.NopCloser(strings.NewReader(tail))}, nil
			})}
			resp, err := mediaDo(c, req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			got, err := io.ReadAll(resp.Body)
			if tc.reject {
				if err == nil || string(got) != "abc" || calls != 2 {
					t.Fatalf("mixed revisions: got %q, err %v, calls %d", got, err, calls)
				}
			} else if err != nil || string(got) != "abcdefgh" || calls != 2 {
				t.Fatalf("matching/omitted validator: got %q, err %v, calls %d", got, err, calls)
			}
		})
	}
}
