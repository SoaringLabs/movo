package kubai

import (
	_ "embed"
	"encoding/binary"
	"encoding/json"
	"sync"

	"github.com/SoaringLabs/movo/kubai/internal/engine"
)

//go:embed catalog.bin
var bundle []byte

type group = engine.Group

// Keep the public v0.2.0 aliases available to existing callers.
type M = engine.M
type A = engine.A
type N = engine.N
type location [2]int

var index map[string]location
var programs []byte

func initVM() {
	if len(bundle) < 8 || string(bundle[:4]) != "MOV2" {
		panic("kubai: unsupported catalog version")
	}
	end := 8 + int(binary.LittleEndian.Uint32(bundle[4:]))
	check(json.Unmarshal(bundle[8:end], &index))
	programs = bundle[end:]
}

type entry struct {
	loc location
	g   *group
}

var cache struct {
	sync.Mutex
	recent []entry
}

// Keep four recently used programs. Live players retain their own group.
func load(loc location) *group {
	cache.Lock()
	defer cache.Unlock()
	for i, e := range cache.recent {
		if e.loc == loc {
			copy(cache.recent[1:i+1], cache.recent[:i])
			cache.recent[0] = e
			return e.g
		}
	}
	g := engine.Decode(programs[loc[0] : loc[0]+loc[1]])
	if len(cache.recent) < 4 {
		cache.recent = append(cache.recent, entry{})
	}
	copy(cache.recent[1:], cache.recent)
	cache.recent[0] = entry{loc, g}
	return g
}

func (theme Theme) create(n string) *engine.Icon {
	assets := load(index[n])
	return engine.NewIcon(assets.Meta[n], theme.paint(n, assets), assets)
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}
