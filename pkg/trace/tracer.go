package trace

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"net/http/httptrace"
	"time"
)

// Result holds the timing and connection data for a request.
type Result struct {
	DNSLookup        time.Duration
	TCPConnection    time.Duration
	TLSHandshake     time.Duration
	ServerProcessing time.Duration
	ContentTransfer  time.Duration
	Total            time.Duration

	// Detailed connection info
	ResolvedIPs      []string
	RemoteAddr       string
	ConnectionReused bool

	// TLS Info
	TLSVersion  uint16
	CipherSuite uint16

	// HTTP Info
	StatusCode int
	Protocol   string
	URL        string

	// Transfer Info
	ContentSize int64
}

// Trace performs a network request and captures detailed timing metrics, following redirects.
func Trace(initialURL string) ([]*Result, error) {
	var results []*Result
	url := initialURL

	for i := 0; i < 10; i++ { // Limit redirects to 10
		result, nextURL, err := Request(url)
		if err != nil {
			return nil, err
		}
		results = append(results, result)

		if nextURL == "" {
			break
		}
		url = nextURL
	}

	return results, nil
}

// Request performs a single network request and captures detailed timing metrics.
func Request(url string) (*Result, string, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, "", fmt.Errorf("failed to create request: %w", err)
	}

	var start, connect, dns, tlsHandshake, serverProcessingStart time.Time
	result := &Result{URL: url}

	trace := &httptrace.ClientTrace{
		DNSStart: func(info httptrace.DNSStartInfo) {
			dns = time.Now()
		},
		DNSDone: func(info httptrace.DNSDoneInfo) {
			result.DNSLookup = time.Since(dns)
			for _, ip := range info.Addrs {
				result.ResolvedIPs = append(result.ResolvedIPs, ip.String())
			}
		},
		// ConnectStart is called multiple times when a connection is attempted on multiple networks.
		// This can happen with IPv4 and IPv6 ("Happy Eyeballs").
		// We only want to record the start time of the first attempt.
		ConnectStart: func(network, addr string) {
			if connect.IsZero() {
				connect = time.Now()
			}
		},
		ConnectDone: func(network, addr string, err error) {
			if err != nil {
				err = fmt.Errorf("failed to connect to %s: %w", addr, err)
				return
			}
			result.TCPConnection = time.Since(connect)
			result.RemoteAddr = addr
		},
		TLSHandshakeStart: func() {
			tlsHandshake = time.Now()
		},
		TLSHandshakeDone: func(state tls.ConnectionState, err error) {
			if err != nil {
				err = fmt.Errorf("TLS handshake failed: %w", err)
				return
			}
			result.TLSHandshake = time.Since(tlsHandshake)
			result.TLSVersion = state.Version
			result.CipherSuite = state.CipherSuite
		},
		WroteRequest: func(info httptrace.WroteRequestInfo) {
			serverProcessingStart = time.Now()
		},
		GotFirstResponseByte: func() {
			result.ServerProcessing = time.Since(serverProcessingStart)
		},
		GotConn: func(connInfo httptrace.GotConnInfo) {
			result.ConnectionReused = connInfo.Reused
		},
	}

	req = req.WithContext(httptrace.WithClientTrace(context.Background(), trace))
	start = time.Now()

	client := &http.Client{
		Timeout: 30 * time.Second,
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

	transferStart := time.Now()
	size, err := io.Copy(io.Discard, resp.Body)
	if err != nil {
		return nil, "", fmt.Errorf("failed to read response body: %w", err)
	}
	result.ContentTransfer = time.Since(transferStart)
	result.ContentSize = size
	result.Total = time.Since(start)

	nextURL := ""
	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		nextURL = resp.Header.Get("Location")
	}

	return result, nextURL, nil
}
