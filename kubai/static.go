package kubai

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/json"
	"github.com/SoaringLabs/movo"
	"sync"
)

// The generated constructor holds the only references to its template and
// programs. Never register these in an init function or a production map.
func (theme Theme) staticPlayer(name, base, badge, template string) *Player {
	g := staticGroup(name, base, badge, template)
	return movo.NewPlayer(newIcon(g.Meta[name], theme.paint(name, g), g), 460)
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
		Meta *meta
		SVG  string
	}
	unpack(template, &data)
	g := &group{Meta: map[string]*meta{name: data.Meta}, Data: map[string]string{name: data.SVG}, global: M{}}
	for _, code := range []string{base, badge} {
		if code == "" {
			continue
		}
		var root N
		unpack(code, &root)
		// Base and badge use separate lexical scopes but share the animation phase.
		evaluate(&root, g.global)
		g.defs = append(g.defs, *g.global["defs"].(*A)...)
	}
	if len(entries) < 32 {
		entries = append(entries, staticEntry{})
	}
	copy(entries[1:], entries)
	entries[0] = staticEntry{name, g}
	staticCache.entries = entries
	return g
}
func unpack(encoded string, out any) {
	b, err := base64.StdEncoding.DecodeString(encoded)
	check(err)
	r, err := gzip.NewReader(bytes.NewReader(b))
	check(err)
	check(json.NewDecoder(r).Decode(out))
	check(r.Close())
}
