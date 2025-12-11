package atomic

import (
	"file-service-go/util/provider"
	"sync/atomic"
)

// Provider is an atomic implementation of provider.Provider
// It uses atomic.Pointer to store the value
// The values stored by this Provider should not need to be turned off or resources released, otherwise use rw.Provider
type Provider[T any] struct {
	value  atomic.Pointer[T]
	update chan struct{}
}

func (p *Provider[T]) Provide() T {
	ptr := p.value.Load()
	if ptr == nil {
		var zero T
		return zero
	}
	return *ptr
}

func (p *Provider[T]) Swap(t T) error {
	p.value.Store(&t)
	return nil
}

func New[T any](value T) provider.Provider[T] {
	var p Provider[T]
	p.value.Store(&value)
	return &p
}
