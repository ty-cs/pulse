package cmd

import (
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/url"
	"syscall"

	"github.com/ty-cs/pulse/pkg/trace"
)

// describeError explains why a request failed, without the layers of Go's network errors.
func describeError(err error) string {
	var urlErr *url.Error
	if !errors.As(err, &urlErr) {
		return err.Error()
	}

	var dnsErr *net.DNSError
	var certErr *tls.CertificateVerificationError
	switch {
	case errors.As(err, &dnsErr) && dnsErr.IsNotFound:
		return fmt.Sprintf("could not find the host %q", dnsErr.Name)
	case errors.Is(err, syscall.ECONNREFUSED):
		return fmt.Sprintf("%s refused the connection", urlErr.URL)
	case errors.As(err, &certErr):
		return fmt.Sprintf("could not trust the certificate of %s: %v", urlErr.URL, certErr.Err)
	case urlErr.Timeout():
		return fmt.Sprintf("%s did not respond within %v", urlErr.URL, trace.Timeout)
	default:
		return fmt.Sprintf("could not load %s: %v", urlErr.URL, urlErr.Err)
	}
}
