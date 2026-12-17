// Package motion plays trusted, generated Kubai geometry without a catalog,
// SVG renderer or clock. Hosts own input, scheduling and painting.
package motion

import (
	"math"
	"strconv"
	"sync"

	"github.com/SoaringLabs/movo/kubai/internal/engine"
)

// Pose belongs to a single view. Serialize access on the host's render thread.
// Each generated constructor starts at rest with independent mutable geometry.
type Pose struct {
	icon *engine.Icon
}

type program struct {
	base, badge, data string
	group             *engine.Group
	native            engine.Native
}

// Key by the complete program, since different revisions can use the same ID.
// Live poses retain their data after eviction.
var cache struct {
	sync.Mutex
	recent []*program
}

// NewV1 is the entry point for the v1 generator. Only pass trusted constants
// from that generator. Malformed or unsupported programs may panic.
func NewV1(base, badge, data string) *Pose {
	p := load(base, badge, data)
	return &Pose{icon: p.native.Pose(p.group)}
}

func load(base, badge, data string) *program {
	cache.Lock()
	defer cache.Unlock()
	entries := cache.recent
	for i, p := range entries {
		if p.base == base && p.badge == badge && p.data == data {
			copy(entries[1:i+1], entries[:i])
			entries[0] = p
			return p
		}
	}
	p := &program{base: base, badge: badge, data: data, group: engine.Programs(base, badge)}
	engine.Unpack(data, &p.native)
	if len(entries) < 32 {
		entries = append(entries, nil)
	}
	copy(entries[1:], entries)
	entries[0] = p
	cache.recent = entries
	return p
}

// Begin snapshots the last sampled pose. Call once per target change.
// Attributes remain unchanged until the next sample.
func (p *Pose) Begin(hover, active bool) { p.icon.Begin(hover, active) }

// Sample takes linear progress and applies Kubai's own easing.
func (p *Pose) Sample(progress float64) { p.icon.Sample(unit(progress), false) }

// SampleEased accepts the host's already eased progress. Pass 1 to settle
// immediately. Both sampling methods clamp to [0,1] and reject nonfinite
// input with a panic. Sampling before Begin leaves the initial pose intact.
func (p *Pose) SampleEased(progress float64) { p.icon.Sample(unit(progress), true) }

func unit(x float64) float64 {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		panic("motion: nonfinite progress")
	}
	return min(1, max(0, x))
}

// Attr reads an attribute by Kubai data-n and SVG attribute name.
// Removed or unknown attributes return false. Returned strings remain valid.
func (p *Pose) Attr(name, key string) (string, bool) { return p.icon.Attr(name, key) }

// Number reads a finite scalar. Paths, transforms and missing values return false.
func (p *Pose) Number(name, key string) (float64, bool) {
	s, ok := p.Attr(name, key)
	if !ok {
		return 0, false
	}
	n, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
		return 0, false
	}
	return n, true
}
