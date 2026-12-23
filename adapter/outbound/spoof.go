package outbound

import (
	"context"
	"errors"
	"fmt"
	"net"
	"runtime"
	"strconv"
	"strings"

	"github.com/metacubex/mihomo/component/decoy"
	"github.com/metacubex/mihomo/component/tlsspoof"
	C "github.com/metacubex/mihomo/constant"
)

// SpoofOptions sends a ClientHello naming SNI ahead of the real TLS handshake,
// so that a middlebox filtering by server name sees SNI instead.
type SpoofOptions struct {
	SNI    string `proxy:"sni,omitempty"`
	Method string `proxy:"method,omitempty"`
	Count  int    `proxy:"count,omitempty"`
	TTL    int    `proxy:"ttl,omitempty"`
}

type spoofDialer struct {
	C.Dialer
	sni    string
	method tlsspoof.Method
	count  int
	ttl    uint8
	// Decoy222 is nil for every other method
	decoy *decoy.Option
}

// wrapDialer returns d unchanged when spoofing is not configured. serverName is
// the name the real handshake carries.
func (o SpoofOptions) wrapDialer(d C.Dialer, basic BasicOption, tlsEnabled bool, serverName string) (C.Dialer, error) {
	if o.SNI == "" {
		if o.Method != "" || o.Count != 0 || o.TTL != 0 {
			return nil, errors.New("spoof-opts needs sni")
		}
		return d, nil
	}
	sni, method, err := tlsspoof.ParseOptions(o.SNI, o.Method)
	if err != nil {
		return nil, fmt.Errorf("spoof-opts: %w", err)
	}
	switch {
	case !tlsEnabled:
		return nil, errors.New("spoof-opts needs tls")
	case basic.TFO || basic.MPTCP:
		return nil, errors.New("spoof-opts can't be combined with tfo or mptcp")
	case basic.DialerProxy != "" || basic.DialerForAPI != nil:
		return nil, errors.New("spoof-opts needs a direct connection, it can't be combined with dialer-proxy")
	case net.ParseIP(serverName) != nil:
		return nil, errors.New("spoof-opts needs a domain as the TLS server name")
	case strings.EqualFold(sni, serverName):
		return nil, errors.New("spoof-opts: sni must differ from the TLS server name")
	}
	if o.TTL < 0 || o.TTL > 255 {
		return nil, fmt.Errorf("spoof-opts: ttl must be between 1 and 255, got %d", o.TTL)
	}
	ttl, err := tlsspoof.ParseTTL(method, int32(o.TTL))
	if err != nil {
		return nil, fmt.Errorf("spoof-opts: %w", err)
	}
	s := &spoofDialer{Dialer: d, sni: sni, method: method, count: o.Count, ttl: ttl}
	if method == tlsspoof.MethodDecoy222 {
		if runtime.GOOS != "linux" && runtime.GOOS != "android" && runtime.GOOS != "windows" {
			return nil, errors.New("spoof-opts: decoy222 works only on Linux, Android and Windows")
		}
		drop := "auto"
		if ttl != 0 {
			drop = strconv.Itoa(int(ttl))
		}
		option, ok := decoy.Parse("hello." + drop + "." + sni)
		if !ok {
			return nil, fmt.Errorf("spoof-opts: decoy222 can't use sni %q", sni)
		}
		s.decoy = option
	}
	return s, nil
}

// spoofServerName is the name the real handshake of an outbound carries.
func spoofServerName(configured, network string, ws WSOptions, server string) string {
	if configured != "" {
		return configured
	}
	if network == "ws" {
		for key, value := range ws.Headers {
			if strings.EqualFold(key, "Host") && value != "" {
				return value
			}
		}
	}
	return server
}

func (s *spoofDialer) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	conn, err := s.Dialer.DialContext(ctx, network, address)
	if err != nil || !strings.HasPrefix(network, "tcp") {
		return conn, err
	}
	var wrapped net.Conn
	if s.decoy != nil {
		// the connection outlives ctx, which only bounds the dial
		wrapped, err = decoy.NewConn(context.Background(), conn, s.decoy, decoy.DialControllers())
	} else {
		wrapped, err = tlsspoof.NewConn(conn, s.method, s.sni, s.count, s.ttl)
	}
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("tls spoof: %w", err)
	}
	return wrapped, nil
}
