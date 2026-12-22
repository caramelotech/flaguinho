package main

import (
	"sync/atomic"
	"time"
)

type expectation struct {
	active     bool
	propagated time.Time
}

func (e *expectation) settledAt(now time.Time) bool {
	return e != nil && now.After(e.propagated)
}

type publishedValue struct {
	latest atomic.Pointer[expectation]
}

func (p *publishedValue) startChange() { p.latest.Store(nil) }

func (p *publishedValue) publish(active bool, propagated time.Time) {
	p.latest.Store(&expectation{active, propagated})
}

func (p *publishedValue) current() *expectation { return p.latest.Load() }
