package kubai

import (
	"sync"

	"github.com/SoaringLabs/movo"
	"github.com/SoaringLabs/movo/kubai/internal/engine"
)

// The generated constructor holds the only references to its template and
// programs. Never register these in an init function or a production map.
func (theme Theme) staticPlayer(name, base, badge, template string) *Player {
	g := staticGroup(name, base, badge, template)
	return movo.NewPlayer(engine.NewIcon(g.Meta[name], theme.paint(name, g), g), 460)
}

var staticCache struct {
	sync.Mutex
	entries []staticEntry
}

type staticEntry struct {
	name  string
	group *group
}

func staticGroup(name, base, badge, template string) *group {
	staticCache.Lock()
	defer staticCache.Unlock()
	entries := staticCache.entries
	for i, e := range entries {
		if e.name == name {
			copy(entries[1:i+1], entries[:i])
			entries[0] = e
			return e.group
		}
	}
	var data struct {
		Meta *engine.Meta
		SVG  string
	}
	engine.Unpack(template, &data)
	g := engine.Programs(base, badge)
	g.Meta = map[string]*engine.Meta{name: data.Meta}
	g.Data = map[string]string{name: data.SVG}
	if len(entries) < 32 {
		entries = append(entries, staticEntry{})
	}
	copy(entries[1:], entries)
	entries[0] = staticEntry{name, g}
	staticCache.entries = entries
	return g
}
