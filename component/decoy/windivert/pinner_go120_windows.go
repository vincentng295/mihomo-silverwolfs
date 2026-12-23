//go:build !go1.21

package windivert

import "sync"

// Before Go 1.21 the collector never moves heap objects; holding them in a
// global map keeps them on the heap and alive while the driver writes to them.
var pinned sync.Map

type pinnerType struct{ refs []any }

func (p *pinnerType) Pin(v any) {
	p.refs = append(p.refs, v)
	pinned.Store(v, struct{}{})
}

func (p *pinnerType) Unpin() {
	for _, v := range p.refs {
		pinned.Delete(v)
	}
	p.refs = nil
}
