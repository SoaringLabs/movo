package movo

import (
	"math"
	"sync"
	"testing"
)

type probe struct {
	progress      float64
	events        int
	hover, active bool
}

func (q *probe) Reset() string         { *q = probe{}; return "idle" }
func (q *probe) Begin(h, a bool)       { q.events++; q.hover = h; q.active = a }
func (q *probe) Draw(u float64) string { q.progress = u; return "drawn" }
func TestPlayback(t *testing.T) {
	q := new(probe)
	p := NewPlayer(q, 100)
	if p.Frame(10) != "idle" || p.Running() {
		t.Fatal("initial pose")
	}
	p.Hover(10, true)
	p.Hover(20, true)
	for _, ms := range []float64{60, 50, math.NaN(), math.Inf(1)} {
		p.Frame(ms)
		if q.progress != .5 || q.events != 1 || !p.Running() {
			t.Fatal(ms, *q)
		}
	}
	p.Active(60, true)
	p.Hover(70, false)
	if !q.active || q.hover || q.events != 3 {
		t.Fatal(*q)
	}
	p.Frame(170)
	if q.progress != 1 || p.Running() {
		t.Fatal("did not settle")
	}
	p.Reset()
	if p.Frame(0) != "idle" || p.Running() {
		t.Fatal("reset")
	}
	p.Hover(0, true)
	p.Frame(10)
	if q.progress != .1 {
		t.Fatal("clock not reset")
	}
}
func TestInstant(t *testing.T) {
	q := new(probe)
	p := NewPlayer(q, 0)
	p.Active(0, true)
	p.Frame(0)
	if q.progress != 1 || p.Running() {
		t.Fatal("expected final pose")
	}
}
func TestConcurrentPlayer(t *testing.T) {
	p := NewPlayer(new(probe), 10)
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 100 {
				p.Hover(0, true)
				p.Active(1, true)
				p.Frame(2)
				p.Running()
				p.Reset()
			}
		})
	}
	wg.Wait()
}
