// Package movo schedules vector animation programs driven by a host clock.
package movo

import (
	"math"
	"sync"
)

// Program is a stateful renderer owned by one Player. Begin snapshots the
// last drawn pose. Draw takes linear progress in [0,1] and returns SVG.
// Reset restores the initial state and returns its SVG. Implementations
// must not call back into their Player.
type Program interface {
	Reset() string
	Begin(hover, active bool)
	Draw(progress float64) string
}

// Player serializes input and rendering. Do not copy a Player after creation.
type Player struct {
	mu                     sync.Mutex
	program                Program
	duration, start, last  float64
	hover, active, running bool
	svg                    string
}

// NewPlayer takes ownership of program. Times are milliseconds. A zero
// duration produces the final pose on the next frame (reduced motion).
func NewPlayer(program Program, durationMS float64) *Player {
	if program == nil || durationMS < 0 || math.IsNaN(durationMS) || math.IsInf(durationMS, 0) {
		panic("movo: invalid program or duration")
	}
	return &Player{program: program, duration: durationMS, svg: program.Reset()}
}
func (p *Player) clock(t float64) float64 {
	if t >= p.last && !math.IsInf(t, 0) {
		p.last = t
	}
	return p.last
}

// Frame advances the monotonic clock. Stale or nonfinite times reuse the last timestamp.
func (p *Player) Frame(ms float64) string {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := p.clock(ms)
	if p.running {
		u := 1.
		if p.duration > 0 {
			u = min(1., (now-p.start)/p.duration)
		}
		p.svg = p.program.Draw(u)
		p.running = u < 1
	}
	return p.svg
}
func (p *Player) event(ms float64, flag *bool, on bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := p.clock(ms)
	if *flag == on {
		return
	}
	*flag = on
	p.program.Begin(p.hover, p.active)
	p.start = now
	p.running = true
}

// Hover starts or reverses hover motion from the last visible pose.
func (p *Player) Hover(ms float64, on bool) { p.event(ms, &p.hover, on) }

// Active changes a toggle state.
func (p *Player) Active(ms float64, on bool) { p.event(ms, &p.active, on) }

// Running reports whether the host should request another frame.
func (p *Player) Running() bool { p.mu.Lock(); defer p.mu.Unlock(); return p.running }

// Reset clears the clock, input and current pose for reuse.
func (p *Player) Reset() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.hover, p.active, p.running = false, false, false
	p.start, p.last = 0, 0
	p.svg = p.program.Reset()
}
