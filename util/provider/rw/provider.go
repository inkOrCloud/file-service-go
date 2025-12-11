package rw

import (
	"file-service-go/util/provider"
	"sync"
)

type CloseHandler[T any] func(T) error

type Provider[T any] struct {
	mu           sync.RWMutex
	value        T
	closeHandler CloseHandler[T]
}

func (p *Provider[T]) Provide() T {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.value
}

func (p *Provider[T]) Swap(t T) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.closeHandler != nil {
		if err := p.closeHandler(p.value); err != nil {
			return err
		}
	}

	p.value = t
	return nil
}

func New[T any](value T, closeHandler CloseHandler[T]) provider.Provider[T] {
	var p Provider[T]
	p.value = value
	p.closeHandler = closeHandler

	return &p
}
