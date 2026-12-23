package trace

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptrace"
	"sync"
	"time"
)

// MaxRedirects is the number of redirects Trace follows before giving up.
const MaxRedirects = 10

// Timeout limits each request, from the DNS lookup to the end of the response.
const Timeout = 30 * time.Second

// ErrTooManyRedirects is returned by Trace when a URL redirects more than MaxRedirects times.
var ErrTooManyRedirects = fmt.Errorf("stopped after %d redirects", MaxRedirects)

// Result holds the timing and connection data for a request.
type Result struct {
	DNSLookup        time.Duration
	TCPConnection    time.Duration
	TLSHandshake     time.Duration
	ServerProcessing time.Duration
	ContentTransfer  time.Duration
	Total            time.Duration

	// When each phase began, measured from the start of the request
	DNSStart      time.Duration
	TCPStart      time.Duration
	TLSStart      time.Duration
	ServerStart   time.Duration
	TransferStart time.Duration

	// Detailed connection info
	ResolvedIPs      []string
	LocalAddr        string
	RemoteAddr       string
	ConnectionReused bool

	// TLS Info
	TLSVersion  uint16
	CipherSuite uint16
	ALPN        string            // Negotiated application protocol, such as "h2"
	Certificate *x509.Certificate // The server's own certificate

	// HTTP Info
	StatusCode int
	Protocol   string
	URL        string
	Header     http.Header

	// Transfer Info. ContentSize counts the bytes received, before any decompression.
	ContentSize int64
}

// Trace performs a network request and captures detailed timing metrics, following redirects.
// If a hop fails, the results of the hops that completed are returned along with the error.
func Trace(initialURL string) ([]*Result, error) {
	var results []*Result
	url := initialURL

	for i := 0; i <= MaxRedirects; i++ {
		result, nextURL, err := Request(url)
		if err != nil {
			return results, err
		}
		results = append(results, result)
		if nextURL == "" {
			return results, nil
		}
		url = nextURL
	}

	return results, ErrTooManyRedirects
}

// Request performs a single network request and captures detailed timing metrics.
// It also returns the absolute URL of the next hop if the response is a redirect.
func Request(url string) (*Result, string, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, "", fmt.Errorf("failed to create request: %w", err)
	}

	// Asking for gzip explicitly stops the transport from decompressing the body,
	// so that the size and speed reflect what was sent over the network.
	req.Header.Set("Accept-Encoding", "gzip")

	// The callbacks run on the transport's goroutines, in no guaranteed order between them,
	// and may still run after the request is done. They only record times and addresses under
	// the lock; durations are computed once the response has been read.
	var (
		mu                        sync.Mutex
		dnsStart, dnsDone         time.Time
		connectStart, connectDone time.Time
		tlsStart, tlsDone         time.Time
		wroteRequest, firstByte   time.Time
		resolvedIPs               []string
		localAddr, remoteAddr     string
		reused                    bool
	)
	result := &Result{URL: url}

	trace := &httptrace.ClientTrace{
		DNSStart: func(info httptrace.DNSStartInfo) {
			mu.Lock()
			defer mu.Unlock()
			dnsStart = time.Now()
		},
		DNSDone: func(info httptrace.DNSDoneInfo) {
			mu.Lock()
			defer mu.Unlock()
			dnsDone = time.Now()
			resolvedIPs = nil
			for _, ip := range info.Addrs {
				resolvedIPs = append(resolvedIPs, ip.String())
			}
		},
		// With "Happy Eyeballs", IPv4 and IPv6 connections are attempted in parallel. The phase
		// runs from the start of the first attempt to the first success, which is the one used.
		ConnectStart: func(network, addr string) {
			mu.Lock()
			defer mu.Unlock()
			if connectStart.IsZero() {
				connectStart = time.Now()
			}
		},
		ConnectDone: func(network, addr string, err error) {
			mu.Lock()
			defer mu.Unlock()
			if err == nil && connectDone.IsZero() {
				connectDone = time.Now()
			}
		},
		TLSHandshakeStart: func() {
			mu.Lock()
			defer mu.Unlock()
			tlsStart = time.Now()
		},
		TLSHandshakeDone: func(state tls.ConnectionState, err error) {
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				tlsDone = time.Now()
			}
		},
		GotConn: func(connInfo httptrace.GotConnInfo) {
			mu.Lock()
			defer mu.Unlock()
			reused = connInfo.Reused
			localAddr = connInfo.Conn.LocalAddr().String()
			remoteAddr = connInfo.Conn.RemoteAddr().String()
		},
		WroteRequest: func(info httptrace.WroteRequestInfo) {
			mu.Lock()
			defer mu.Unlock()
			wroteRequest = time.Now()
		},
		GotFirstResponseByte: func() {
			mu.Lock()
			defer mu.Unlock()
			firstByte = time.Now()
		},
	}

	req = req.WithContext(httptrace.WithClientTrace(context.Background(), trace))
	start := time.Now()

	client := &http.Client{
		Timeout: Timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("failed to execute request: %w", err)
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			fmt.Printf("failed to close response body: %v\n", err)
		}
	}(resp.Body)

	result.StatusCode = resp.StatusCode
	result.Protocol = resp.Proto
	result.Header = resp.Header
	if resp.TLS != nil { // Also set when the connection is reused
		result.TLSVersion = resp.TLS.Version
		result.CipherSuite = resp.TLS.CipherSuite
		result.ALPN = resp.TLS.NegotiatedProtocol
		if len(resp.TLS.PeerCertificates) > 0 {
			result.Certificate = resp.TLS.PeerCertificates[0]
		}
	}

	size, err := io.Copy(io.Discard, resp.Body)
	if err != nil {
		return nil, "", fmt.Errorf("failed to read response body: %w", err)
	}
	end := time.Now()
	result.ContentSize = size
	result.Total = end.Sub(start)

	mu.Lock()
	defer mu.Unlock()
	result.ConnectionReused = reused
	result.LocalAddr = localAddr
	result.RemoteAddr = remoteAddr
	if !reused {
		result.ResolvedIPs = resolvedIPs
		result.DNSLookup = elapsed(dnsStart, dnsDone)
		result.TCPConnection = elapsed(connectStart, connectDone)
		result.TLSHandshake = elapsed(tlsStart, tlsDone)
		result.DNSStart = elapsed(start, dnsStart)
		result.TCPStart = elapsed(start, connectStart)
		result.TLSStart = elapsed(start, tlsStart)
	}
	result.ServerProcessing = elapsed(wroteRequest, firstByte)
	result.ContentTransfer = elapsed(firstByte, end)
	result.ServerStart = elapsed(start, wroteRequest)
	result.TransferStart = elapsed(start, firstByte)

	if resp.StatusCode < 300 || resp.StatusCode >= 400 {
		return result, "", nil
	}
	location, err := resp.Location() // Resolves relative locations
	if errors.Is(err, http.ErrNoLocation) {
		return result, "", nil
	}
	if err != nil {
		return nil, "", fmt.Errorf("invalid redirect location: %w", err)
	}

	return result, location.String(), nil
}

// elapsed returns the time between two events, or 0 if either did not happen or if they were
// recorded out of order, which is possible when a response arrives almost instantly.
func elapsed(from, to time.Time) time.Duration {
	if from.IsZero() || to.IsZero() || to.Before(from) {
		return 0
	}
	return to.Sub(from)
}
