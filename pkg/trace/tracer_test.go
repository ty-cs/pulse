package trace

import (
	"bytes"
	"compress/gzip"
	"crypto/tls"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func redirectTo(location string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", location)
		w.WriteHeader(http.StatusFound)
	}
}

func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/ok", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "ok")
	})
	mux.HandleFunc("/relative", redirectTo("/ok"))
	mux.HandleFunc("/loop", redirectTo("/loop"))
	mux.HandleFunc("/invalid", redirectTo("http://[bad"))
	mux.HandleFunc("/no-location", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotModified)
	})
	return mux
}

func newServer(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(newMux())
	t.Cleanup(server.Close)
	return server
}

func TestTraceFollowsRelativeRedirect(t *testing.T) {
	server := newServer(t)

	results, err := Trace(server.URL + "/relative")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 {
		t.Fatalf("got %d results, want 2", len(results))
	}
	if want := server.URL + "/ok"; results[1].URL != want {
		t.Errorf("second hop URL = %q, want %q", results[1].URL, want)
	}
	if results[1].StatusCode != http.StatusOK {
		t.Errorf("second hop status = %d, want 200", results[1].StatusCode)
	}
}

func TestTraceKeepsCompletedHopsOnError(t *testing.T) {
	closed := httptest.NewServer(nil)
	closed.Close()
	server := httptest.NewServer(redirectTo(closed.URL))
	t.Cleanup(server.Close)

	results, err := Trace(server.URL)
	if err == nil {
		t.Fatal("expected an error from the unreachable second hop")
	}
	if len(results) != 1 {
		t.Fatalf("got %d results, want the 1 completed hop", len(results))
	}
}

func TestTraceInvalidLocation(t *testing.T) {
	if _, err := Trace(newServer(t).URL + "/invalid"); err == nil {
		t.Fatal("expected an error for an invalid location")
	}
}

func TestTraceStopsAtRedirectLimit(t *testing.T) {
	results, err := Trace(newServer(t).URL + "/loop")
	if !errors.Is(err, ErrTooManyRedirects) {
		t.Fatalf("got error %v, want ErrTooManyRedirects", err)
	}
	if want := MaxRedirects + 1; len(results) != want {
		t.Errorf("got %d results, want %d", len(results), want)
	}
}

func TestTraceRedirectStatusWithoutLocation(t *testing.T) {
	results, err := Trace(newServer(t).URL + "/no-location")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("got %d results, want 1", len(results))
	}
}

func TestReusedConnectionKeepsDetails(t *testing.T) {
	server := httptest.NewTLSServer(newMux())
	t.Cleanup(server.Close)

	// Trust the test server's certificate for the duration of the test.
	original := http.DefaultTransport
	http.DefaultTransport = server.Client().Transport
	t.Cleanup(func() { http.DefaultTransport = original })

	results, err := Trace(server.URL + "/relative")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 {
		t.Fatalf("got %d results, want 2", len(results))
	}
	first, second := results[0], results[1]
	if first.ConnectionReused || !second.ConnectionReused {
		t.Fatalf("reused = %v, %v; want false, true", first.ConnectionReused, second.ConnectionReused)
	}
	if want := server.Listener.Addr().String(); second.RemoteAddr != want {
		t.Errorf("RemoteAddr = %q, want %q", second.RemoteAddr, want)
	}
	if second.TLSVersion != tls.VersionTLS13 || second.CipherSuite != first.CipherSuite {
		t.Errorf("TLS details = %x, %x; want the first hop's %x, %x",
			second.TLSVersion, second.CipherSuite, first.TLSVersion, first.CipherSuite)
	}
	if got := strings.Count(FormatResult(first), "] reused"); got != 0 {
		t.Errorf("first hop shows %d reused phases, want 0", got)
	}
	if got := strings.Count(FormatResult(second), "] reused"); got != 3 {
		t.Errorf("second hop shows %d reused phases, want 3", got)
	}
}

func TestContentSizeIsCompressedSize(t *testing.T) {
	var body bytes.Buffer
	gz := gzip.NewWriter(&body)
	_, _ = gz.Write(bytes.Repeat([]byte("a"), 1_000_000))
	_ = gz.Close()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			t.Error("request does not accept gzip")
		}
		w.Header().Set("Content-Encoding", "gzip")
		_, _ = w.Write(body.Bytes())
	}))
	t.Cleanup(server.Close)

	results, err := Trace(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := results[0].ContentSize, int64(body.Len()); got != want {
		t.Errorf("ContentSize = %d, want %d compressed bytes", got, want)
	}
}

func TestPhaseTimings(t *testing.T) {
	const headerDelay, bodyDelay = 100 * time.Millisecond, 200 * time.Millisecond
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(headerDelay)
		_, _ = io.WriteString(w, "first")
		w.(http.Flusher).Flush()
		time.Sleep(bodyDelay)
		_, _ = io.WriteString(w, "second")
	}))
	t.Cleanup(server.Close)

	results, err := Trace(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	r := results[0]
	// Sleeps never finish early; allow a little slack for when each side reads its clock.
	const slack = 20 * time.Millisecond
	if r.ServerProcessing < headerDelay-slack || r.ServerProcessing >= bodyDelay {
		t.Errorf("ServerProcessing = %v, want about %v", r.ServerProcessing, headerDelay)
	}
	if r.ContentTransfer < bodyDelay-slack {
		t.Errorf("ContentTransfer = %v, want at least about %v", r.ContentTransfer, bodyDelay)
	}
	if r.TCPConnection <= 0 {
		t.Errorf("TCPConnection = %v, want > 0", r.TCPConnection)
	}
	sum := r.DNSLookup + r.TCPConnection + r.TLSHandshake + r.ServerProcessing + r.ContentTransfer
	if sum > r.Total {
		t.Errorf("phases add up to %v, more than the total %v", sum, r.Total)
	}
}

func TestElapsed(t *testing.T) {
	now := time.Now()
	if got := elapsed(now, now.Add(time.Second)); got != time.Second {
		t.Errorf("elapsed = %v, want 1s", got)
	}
	for _, got := range []time.Duration{
		elapsed(time.Time{}, now), elapsed(now, time.Time{}), elapsed(now.Add(time.Second), now),
	} {
		if got != 0 {
			t.Errorf("elapsed = %v, want 0", got)
		}
	}
}
