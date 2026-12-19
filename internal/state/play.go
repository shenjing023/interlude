package state

import (
	"context"
	"sync"
)

// PlayArbiter enforces "last play intent wins" across cached, direct, and
// asynchronous network-resolved playback requests.
type PlayArbiter struct {
	mu     sync.Mutex
	epoch  uint64
	cancel context.CancelFunc
}

// Begin invalidates any prior play intent, cancels its in-flight context, and
// returns a fresh monotonic epoch and cancellable child context.
func (p *PlayArbiter) Begin(parent context.Context) (uint64, context.Context) {
	if parent == nil {
		parent = context.Background()
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cancel != nil {
		p.cancel()
		p.cancel = nil
	}
	p.epoch++
	ctx, cancel := context.WithCancel(parent)
	p.cancel = cancel
	return p.epoch, ctx
}

// Invalidate cancels any in-flight play resolve and advances the epoch so stale
// callbacks cannot take over playback.
func (p *PlayArbiter) Invalidate() uint64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cancel != nil {
		p.cancel()
		p.cancel = nil
	}
	p.epoch++
	return p.epoch
}

// IsCurrent reports whether epoch still represents the latest play intent.
func (p *PlayArbiter) IsCurrent(epoch uint64) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return epoch != 0 && epoch == p.epoch
}

// Epoch returns the current play intent epoch.
func (p *PlayArbiter) Epoch() uint64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.epoch
}

// Close cancels any active play resolve context.
func (p *PlayArbiter) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cancel != nil {
		p.cancel()
		p.cancel = nil
	}
}
