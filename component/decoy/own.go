package decoy

import (
	"context"
	gonet "net"
	"sync"
	"time"

	"github.com/metacubex/mihomo/component/resolver"
)

var lookupDecoy = func(ctx context.Context, name string) ([]gonet.IP, error) {
	// net.DefaultResolver panics in mihomo: go through its own resolver
	// SystemResolver is only nil outside the mihomo binary, as in tests
	if resolver.SystemResolver == nil {
		return nil, newError("no resolver")
	}
	addrs, err := resolver.LookupIP(ctx, name)
	ips := make([]gonet.IP, len(addrs))
	for i, addr := range addrs {
		ips[i] = addr.AsSlice()
	}
	return ips, err
}

var (
	foreignMu   sync.Mutex
	foreignSeen = map[string]bool{}
)

// Some filters honour an allowed name only on that name's own addresses.
func foreignAddress(ctx context.Context, name string, ip gonet.IP) bool {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	own, err := lookupDecoy(ctx, name)
	if err != nil || len(own) == 0 {
		return false
	}
	for _, o := range own {
		if o.Equal(ip) {
			return false
		}
	}
	return true
}

func warnForeignAddress(ctx context.Context, name string, ip gonet.IP) {
	if name == "" {
		return
	}
	key := name + "|" + ip.String()
	foreignMu.Lock()
	seen := foreignSeen[key]
	if len(foreignSeen) >= 1024 {
		foreignSeen = map[string]bool{}
	}
	foreignSeen[key] = true
	foreignMu.Unlock()
	if seen {
		return
	}
	if foreignAddress(withoutCancel(ctx), name, ip) {
		logWarning(ctx, "Decoy222: ", ip, " is not an address of ", name, ". some filters count the decoy only on the name's own addresses: use ", name, " as the outbound address")
	}
}
