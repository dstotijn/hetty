package proxy

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestGunzipResponseBodyEmptyBody(t *testing.T) {
	t.Parallel()

	t.Run("HEAD response", func(t *testing.T) {
		t.Parallel()

		res := &http.Response{
			Header:  http.Header{"Content-Encoding": []string{"gzip"}},
			Body:    http.NoBody,
			Request: &http.Request{Method: http.MethodHead},
		}

		if err := gunzipResponseBody(res); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if got := res.Header.Get("Content-Encoding"); got != "gzip" {
			t.Fatalf("expected Content-Encoding to be %q, got %q", "gzip", got)
		}
	})

	t.Run("no content response", func(t *testing.T) {
		t.Parallel()

		res := &http.Response{
			StatusCode: http.StatusNoContent,
			Header:     http.Header{"Content-Encoding": []string{"gzip"}},
			Body:       http.NoBody,
			Request:    &http.Request{Method: http.MethodGet},
		}

		if err := gunzipResponseBody(res); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if got := res.Header.Get("Content-Encoding"); got != "gzip" {
			t.Fatalf("expected Content-Encoding to be %q, got %q", "gzip", got)
		}
	})
}

func TestProxyHeadRequestWithGzipHeader(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Encoding", "gzip")
		if r.Method == http.MethodHead {
			return
		}

		gz := gzip.NewWriter(w)
		_, _ = io.WriteString(gz, "hello")
		_ = gz.Close()
	}))
	defer ts.Close()

	caCert, caKey, err := NewCA("Hetty", "Hetty CA", 24*time.Hour)
	if err != nil {
		t.Fatalf("failed to create CA: %v", err)
	}

	p, err := NewProxy(Config{
		CACert: caCert,
		CAKey:  caKey,
	})
	if err != nil {
		t.Fatalf("failed to create proxy: %v", err)
	}

	req := httptest.NewRequest(http.MethodHead, ts.URL+"/", nil)
	rec := httptest.NewRecorder()

	p.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %v, got %v", http.StatusOK, rec.Code)
	}

	if got := rec.Header().Get("Content-Encoding"); got != "gzip" {
		t.Fatalf("expected Content-Encoding to be %q, got %q", "gzip", got)
	}

	req = httptest.NewRequest(http.MethodGet, ts.URL+"/", nil)
	rec = httptest.NewRecorder()

	p.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %v, got %v", http.StatusOK, rec.Code)
	}

	if got := rec.Body.String(); got != "hello" {
		t.Fatalf("expected body %q, got %q", "hello", got)
	}
}
