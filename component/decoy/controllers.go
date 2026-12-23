package decoy

import (
	"syscall"

	"github.com/metacubex/mihomo/component/dialer"
)

// DialControllers returns the dialer controllers that hop probe sockets must go
// through (Android: VPN protect). Probes copy the mark, device and local address
// of the real socket by themselves.
var DialControllers = func() []Controller {
	hook := dialer.DefaultSocketHook
	if hook == nil {
		return nil
	}
	return []Controller{func(network, address string, c syscall.RawConn) error {
		return hook(network, address, c)
	}}
}
