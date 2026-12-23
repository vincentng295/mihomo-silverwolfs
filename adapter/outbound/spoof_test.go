package outbound

import (
	"runtime"
	"testing"
)

func TestSpoofOptionsValidation(t *testing.T) {
	ok := SpoofOptions{SNI: "www.speedtest.net"}
	for name, c := range map[string]struct {
		options SpoofOptions
		basic   BasicOption
		tls     bool
		server  string
	}{
		"method without sni": {options: SpoofOptions{Method: "low-ttl"}, tls: true, server: "a.com"},
		"no tls":             {options: ok, server: "a.com"},
		"ip server name":     {options: ok, tls: true, server: "1.2.3.4"},
		"same as real sni":   {options: ok, tls: true, server: "WWW.speedtest.net"},
		"unknown method":     {options: SpoofOptions{SNI: "b.com", Method: "nope"}, tls: true, server: "a.com"},
		"ttl out of range":   {options: SpoofOptions{SNI: "b.com", Method: "low-ttl", TTL: 300}, tls: true, server: "a.com"},
		"tfo":                {options: ok, basic: BasicOption{TFO: true}, tls: true, server: "a.com"},
		"dialer proxy":       {options: ok, basic: BasicOption{DialerProxy: "x"}, tls: true, server: "a.com"},
	} {
		if _, err := c.options.wrapDialer(nil, c.basic, c.tls, c.server); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if d, err := (SpoofOptions{}).wrapDialer(nil, BasicOption{}, false, "a.com"); err != nil || d != nil {
		t.Errorf("unset options: %v %v", d, err)
	}
	if runtime.GOOS == "linux" {
		for _, method := range []string{"", "wrong-checksum", "wrong-ack", "wrong-md5", "wrong-timestamp", "low-ttl", "decoy222"} {
			o := SpoofOptions{SNI: "www.speedtest.net", Method: method}
			if _, err := o.wrapDialer(nil, BasicOption{}, true, "a.com"); err != nil {
				t.Errorf("%q: %v", method, err)
			}
		}
	}
}
