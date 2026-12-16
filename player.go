// Package motion plays trusted, generated Layered programs. Experimental.
package motion

import (
	"fmt"
	"sync"
)

var once sync.Once
var lock sync.Mutex

// Player holds the pose of one icon. Times are monotonic milliseconds.
// Render a frame before sending any events that share its timestamp.
type Player struct{ p *icon }

// New initializes the embedded catalog on first use.
func New(name string) (*Player, error) {
	once.Do(initVM)
	if _, ok := assets.Meta[name]; !ok {
		return nil, fmt.Errorf("unknown icon %q", name)
	}
	return &Player{create(name)}, nil
}

func (p *Player) step(ms float64, k int) string {
	lock.Lock()
	defer lock.Unlock()
	p.p.step(ms, k)
	return p.p.svg
}

// Frame returns the SVG at ms using the most recently delivered event.
func (p *Player) Frame(ms float64) string { return p.step(ms, 0) }

// Hover starts or reverses hover animation from the last displayed pose.
func (p *Player) Hover(ms float64, on bool) {
	if on {
		p.step(ms, 1)
	} else {
		p.step(ms, 2)
	}
}

// Active updates the click state of a toggle icon.
func (p *Player) Active(ms float64, on bool) {
	if on {
		p.step(ms, 3)
	} else {
		p.step(ms, 4)
	}
}
