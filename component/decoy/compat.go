package decoy

import (
	"context"
	"sync"
	"time"
)

// mihomo still builds with Go 1.20, which lacks min, max, clear and
// context.WithoutCancel.

type ordered interface {
	~int | ~int64 | ~uint32
}

func min[T ordered](a T, more ...T) T {
	for _, b := range more {
		if b < a {
			a = b
		}
	}
	return a
}

func max[T ordered](a T, more ...T) T {
	for _, b := range more {
		if b > a {
			a = b
		}
	}
	return a
}

type detached struct{ context.Context }

func (detached) Deadline() (time.Time, bool) { return time.Time{}, false }
func (detached) Done() <-chan struct{}       { return nil }
func (detached) Err() error                  { return nil }

// withoutCancel keeps ctx's values but not its cancellation.
func withoutCancel(ctx context.Context) context.Context { return detached{ctx} }

// onceValue and onceFunc stand in for sync.OnceValue and sync.OnceFunc.
func onceValue[T any](f func() T) func() T {
	var once sync.Once
	var value T
	return func() T {
		once.Do(func() { value = f() })
		return value
	}
}

func onceFunc(f func()) func() {
	var once sync.Once
	return func() { once.Do(f) }
}
