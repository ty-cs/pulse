package cmd

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/ty-cs/pulse/pkg/trace"
)

func TestDescribeError(t *testing.T) {
	closed := httptest.NewServer(nil)
	closed.Close()
	_, refused := trace.Trace(closed.URL)

	untrusted := httptest.NewTLSServer(http.NotFoundHandler())
	t.Cleanup(untrusted.Close)
	_, certificate := trace.Trace(untrusted.URL)

	wrap := func(err error) error {
		return fmt.Errorf("failed to execute request: %w", &url.Error{Op: "Get", URL: "http://a.test", Err: err})
	}
	tests := []struct {
		err  error
		want string
	}{
		{refused, closed.URL + " refused the connection"},
		{certificate, "could not trust the certificate of " + untrusted.URL + ": x509: "},
		{wrap(&net.DNSError{Name: "a.test", IsNotFound: true}), `could not find the host "a.test"`},
		{wrap(context.DeadlineExceeded), "http://a.test did not respond within 30s"},
		{wrap(errors.New("boom")), "could not load http://a.test: boom"},
		{trace.ErrTooManyRedirects, "stopped after 10 redirects"},
	}
	for _, tt := range tests {
		if got := describeError(tt.err); !strings.HasPrefix(got, tt.want) {
			t.Errorf("got %q, want it to start with %q", got, tt.want)
		}
	}
}
