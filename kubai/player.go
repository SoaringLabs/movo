// Package kubai plays trusted, generated Layered programs. Experimental.
package kubai

import (
	"fmt"
	"github.com/SoaringLabs/movo"
	"sync"
)

var once sync.Once

// Player uses the shared Movo playback clock.
type Player = movo.Player

// New loads the program group containing name on demand.
func New(name string) (*Player, error) { return Theme{}.New(name) }

// New looks up a themed icon by name.
func (theme Theme) New(name string) (*Player, error) {
	once.Do(initVM)
	if _, ok := index[name]; !ok {
		return nil, fmt.Errorf("unknown icon %q", name)
	}
	return movo.NewPlayer(theme.create(name), 460), nil
}
