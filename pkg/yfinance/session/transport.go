package session

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	utls "github.com/refraction-networking/utls"
	"golang.org/x/net/http2"
)

// RoundTripper implements http.RoundTripper with Chrome TLS fingerprint impersonation.
// It automatically handles both HTTP/1.1 and HTTP/2 based on ALPN negotiation.
type RoundTripper struct {
	// Timeout for establishing connections
	DialTimeout time.Duration

	// TLS handshake timeout
	TLSHandshakeTimeout time.Duration

	// Browser fingerprint to use (defaults to Chrome)
	ClientHelloID utls.ClientHelloID

	// cachedTransports stores protocol-specific transports
	cachedTransports sync.Map

	// cachedConnections stores TLS connections for reuse
	mu    sync.Mutex
	conns map[string]net.Conn
}

// NewRoundTripper creates a new RoundTripper with Chrome TLS fingerprint impersonation.
func NewRoundTripper() *RoundTripper {
	return &RoundTripper{
		DialTimeout:         30 * time.Second,
		TLSHandshakeTimeout: 10 * time.Second,
		ClientHelloID:       utls.HelloChrome_Auto,
		conns:               make(map[string]net.Conn),
	}
}

// RoundTrip implements http.RoundTripper.
func (rt *RoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	addr := req.URL.Host
	if req.URL.Port() == "" {
		addr = net.JoinHostPort(req.URL.Host, "443")
	}

	// Create TLS connection with Chrome fingerprint
	tlsConn, err := rt.dialTLS(req.Context(), "tcp", addr)
	if err != nil {
		return nil, err
	}

	// Get the negotiated protocol
	proto := tlsConn.ConnectionState().NegotiatedProtocol

	// Get or create transport for this protocol
	transport, err := rt.getTransport(proto, tlsConn)
	if err != nil {
		_ = tlsConn.Close()
		return nil, err
	}

	return transport.RoundTrip(req)
}

func (rt *RoundTripper) getTransport(proto string, conn net.Conn) (http.RoundTripper, error) {
	switch proto {
	case "h2":
		// Use HTTP/2 transport
		t := &http2.Transport{
			DialTLSContext: func(ctx context.Context, network, addr string, cfg *tls.Config) (net.Conn, error) {
				return rt.dialTLS(ctx, network, addr)
			},
		}
		return t, nil
	default:
		// Use HTTP/1.1 transport
		t := &http.Transport{
			DialTLSContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
				return rt.dialTLS(ctx, network, addr)
			},
			MaxIdleConns:          100,
			IdleConnTimeout:       90 * time.Second,
			TLSHandshakeTimeout:   rt.TLSHandshakeTimeout,
			ExpectContinueTimeout: 1 * time.Second,
		}
		return t, nil
	}
}

// dialTLS creates a TLS connection with Chrome fingerprint impersonation
func (rt *RoundTripper) dialTLS(ctx context.Context, network, addr string) (*utls.UConn, error) {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}

	// Create TCP connection
	var d net.Dialer
	d.Timeout = rt.DialTimeout

	rawConn, err := d.DialContext(ctx, network, addr)
	if err != nil {
		return nil, fmt.Errorf("failed to dial %s: %w", addr, err)
	}

	// Wrap with uTLS for Chrome fingerprint impersonation
	tlsConfig := &utls.Config{
		ServerName: host,
	}

	tlsConn := utls.UClient(rawConn, tlsConfig, rt.ClientHelloID)

	// Set deadline for handshake
	if rt.TLSHandshakeTimeout > 0 {
		_ = tlsConn.SetDeadline(time.Now().Add(rt.TLSHandshakeTimeout))
	}

	// Perform TLS handshake
	if err := tlsConn.Handshake(); err != nil {
		_ = rawConn.Close()
		return nil, fmt.Errorf("TLS handshake failed: %w", err)
	}

	// Clear deadline
	_ = tlsConn.SetDeadline(time.Time{})

	return tlsConn, nil
}

// Close closes all cached connections.
func (rt *RoundTripper) Close() error {
	rt.mu.Lock()
	defer rt.mu.Unlock()

	var errs []error
	for _, conn := range rt.conns {
		if err := conn.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	rt.conns = make(map[string]net.Conn)

	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	return nil
}

// SimpleTransport is a simpler HTTP/1.1-only transport with Chrome fingerprint.
// Use this if you don't need HTTP/2 support.
type SimpleTransport struct {
	DialTimeout         time.Duration
	TLSHandshakeTimeout time.Duration
	ClientHelloID       utls.ClientHelloID
	transport           *http.Transport
	once                sync.Once
}

// NewSimpleTransport creates a simple HTTP/1.1 transport with Chrome fingerprint.
func NewSimpleTransport() *SimpleTransport {
	return &SimpleTransport{
		DialTimeout:         30 * time.Second,
		TLSHandshakeTimeout: 10 * time.Second,
		ClientHelloID:       utls.HelloChrome_Auto,
	}
}

func (st *SimpleTransport) init() {
	st.transport = &http.Transport{
		DialTLSContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return st.dialTLS(ctx, network, addr)
		},
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   10,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   st.TLSHandshakeTimeout,
		ExpectContinueTimeout: 1 * time.Second,
		DisableKeepAlives:     false,
	}
}

// RoundTrip implements http.RoundTripper.
func (st *SimpleTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	st.once.Do(st.init)
	return st.transport.RoundTrip(req)
}

func (st *SimpleTransport) dialTLS(ctx context.Context, network, addr string) (net.Conn, error) {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}

	var d net.Dialer
	d.Timeout = st.DialTimeout

	rawConn, err := d.DialContext(ctx, network, addr)
	if err != nil {
		return nil, fmt.Errorf("failed to dial %s: %w", addr, err)
	}

	// Use HelloChrome_Auto but modify to prefer HTTP/1.1
	// by using a spec that doesn't include h2 in ALPN
	spec, err := utls.UTLSIdToSpec(st.ClientHelloID)
	if err != nil {
		_ = rawConn.Close()
		return nil, fmt.Errorf("failed to get client hello spec: %w", err)
	}

	// Remove h2 from ALPN to force HTTP/1.1
	for i, ext := range spec.Extensions {
		if alpn, ok := ext.(*utls.ALPNExtension); ok {
			newProtos := make([]string, 0, len(alpn.AlpnProtocols))
			for _, p := range alpn.AlpnProtocols {
				if !strings.HasPrefix(p, "h2") {
					newProtos = append(newProtos, p)
				}
			}
			if len(newProtos) == 0 {
				newProtos = []string{"http/1.1"}
			}
			spec.Extensions[i] = &utls.ALPNExtension{AlpnProtocols: newProtos}
			break
		}
	}

	tlsConfig := &utls.Config{
		ServerName: host,
	}

	tlsConn := utls.UClient(rawConn, tlsConfig, utls.HelloCustom)
	if err := tlsConn.ApplyPreset(&spec); err != nil {
		_ = rawConn.Close()
		return nil, fmt.Errorf("failed to apply preset: %w", err)
	}

	// Set deadline for handshake
	if st.TLSHandshakeTimeout > 0 {
		_ = tlsConn.SetDeadline(time.Now().Add(st.TLSHandshakeTimeout))
	}

	// Perform TLS handshake
	if err := tlsConn.Handshake(); err != nil {
		_ = rawConn.Close()
		return nil, fmt.Errorf("TLS handshake failed: %w", err)
	}

	// Clear deadline
	_ = tlsConn.SetDeadline(time.Time{})

	return tlsConn, nil
}

// NewClient creates an http.Client with Chrome TLS fingerprint impersonation.
func NewClient() *http.Client {
	return &http.Client{
		Transport: NewSimpleTransport(),
		Timeout:   120 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return fmt.Errorf("too many redirects")
			}
			return nil
		},
	}
}

// NewClientWithCookieJar creates an http.Client with cookie support.
func NewClientWithCookieJar(jar http.CookieJar) *http.Client {
	client := NewClient()
	client.Jar = jar
	return client
}
