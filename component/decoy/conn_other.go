//go:build !linux && !windows

package decoy

import (
	"context"
	"net"
)

func newDecoyConn(context.Context, net.Conn, *decoyOption, []Controller) (net.Conn, error) {
	return nil, newError("Decoy222 works only on Linux, Android and Windows")
}

func MeasureHop(context.Context, net.Conn) int { return -1 }
