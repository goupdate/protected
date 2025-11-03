package protected

import (
	"fmt"
	"sync"
	"encoding/json"
)

// Protected provides thread-safe access to a value of any type.
type Protected[T any] struct {
	mu  sync.RWMutex
	val T
}

// New creates a new Protected instance.
func New[T any](initial T) *Protected[T] {
	return &Protected[T]{
		val: initial,
	}
}

// To string converter
func (p *Protected[T]) String() string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return fmt.Sprint(p.val)
}

// Get safely retrieves the value.
func (p *Protected[T]) Get() T {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.val
}

// Set safely updates the value.
func (p *Protected[T]) Set(val T) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.val = val
}

// Update safely updates the value using a provided function.
func (p *Protected[T]) Update(updateFunc func(val T) T) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.val = updateFunc(p.val)
}

func (p *Protected[T]) DoWithLock(action func(val *T)) {
	p.mu.Lock()
	defer p.mu.Unlock()
	action(&p.val)
}

func (p *Protected[T]) DoWithRLock(action func(val *T)) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	action(&p.val)
}


// MarshalJSON implements json.Marshaler interface.
func (p *Protected[T]) MarshalJSON() ([]byte, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return json.Marshal(p.val)
}

// UnmarshalJSON implements json.Unmarshaler interface.
func (p *Protected[T]) UnmarshalJSON(data []byte) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	return json.Unmarshal(data, &p.val)
}