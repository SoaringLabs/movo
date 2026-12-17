package kubai

import (
	"compress/gzip"
	"encoding/json"
	"io"
	"os"
	"sort"
	"testing"
)

func TestCatalog(t *testing.T) {
	once.Do(initVM)
	if len(index) == 0 {
		t.Fatal("empty catalog")
	}
	for _, name := range namesByGroup() {
		t.Run(name, func(t *testing.T) {
			p, err := New(name)
			check(err)
			p.Hover(0, true)
			p.Frame(107)
			p.Hover(110, false)
			p.Frame(171)
			p.Hover(172, true)
			p.Frame(489)
			p.Frame(701)
			if p.Frame(701) == "" {
				t.Fatal("empty svg")
			}
		})
	}
}
func TestReplay(t *testing.T) {
	once.Do(initVM)
	files := []string{"fixtures.gz"}
	if v := os.Getenv("REPLAY"); v != "" {
		files = []string{v}
	}
	for _, file := range files {
		f, e := os.Open(file)
		check(e)
		defer f.Close()
		r, e := gzip.NewReader(f)
		check(e)
		defer r.Close()
		d := json.NewDecoder(r)
		var p *Player
		count := 0
		for {
			var a struct {
				N, S, H, Kind string
				On            bool
				K             int
				T             float64
			}
			if err := d.Decode(&a); err == io.EOF {
				break
			} else {
				check(err)
			}
			if a.K == 0 {
				p, e = New(a.N)
				check(e)
			}
			svg := p.Frame(a.T)
			if got := hash(svg); got != a.H {
				t.Fatalf("%s %s %d got %s want %s", a.N, a.S, a.K, got, a.H)
			}
			k := 0
			if a.Kind == "hover" {
				k = 2
			} else if a.Kind == "state" {
				k = 4
			}
			if k != 0 {
				if a.On {
					k--
				}
				if k <= 2 {
					p.Hover(a.T, k == 1)
				} else {
					p.Active(a.T, k == 3)
				}
			}
			count++
		}
		if count == 0 {
			t.Fatal("no frames")
		}
		t.Log(count)
	}
}

func TestPublic(t *testing.T) {
	if _, err := New("missing-icon-xyz"); err == nil {
		t.Fatal("unknown accepted")
	}
	p, err := New("camera")
	check(err)
	before := p.Frame(0)
	p.Hover(8, true)
	if p.Frame(120) == before {
		t.Fatal("static pose")
	}
	p.Hover(128, false)
	p.Frame(600)
}

func namesByGroup() []string {
	var names []string
	for n := range index {
		names = append(names, n)
	}
	sort.Slice(names, func(i, j int) bool { return index[names[i]][0] < index[names[j]][0] })
	return names
}

func TestResetAndReuse(t *testing.T) {
	for _, makePlayer := range []func() *Player{CameraPlus, WifiOff, Shuffle, func() *Player { p, e := New("search"); check(e); return p }} {
		p := makePlayer()
		initial := p.Frame(0)
		p.Hover(0, true)
		pose := p.Frame(150)
		for range 250 {
			p.Active(160, true)
			p.Frame(320)
			p.Reset()
			if p.Frame(0) != initial || p.Running() {
				t.Fatal("reset left stale state")
			}
			p.Hover(0, true)
			if p.Frame(150) != pose {
				t.Fatal("pose changed after reset")
			}
		}
		p.Frame(700)
		if n := testing.AllocsPerRun(100, func() { p.Frame(701) }); n != 0 {
			t.Fatalf("settled frame allocated %v", n)
		}
	}
}

func BenchmarkCamera(b *testing.B) {
	p := Camera()
	p.Hover(0, true)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if i%24 == 0 {
			p.Hover(float64(i*16), i%48 == 0)
		}
		p.Frame(float64(i * 16))
	}
}

// Shuffle exercises both sides of a curved ribbon. Computing the entire
// offset path for each vertex previously allocated about 1.9 MB per frame.
func BenchmarkShuffle(b *testing.B) {
	p := Shuffle()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ms := float64(i * 16)
		if i%20 == 0 {
			p.Hover(ms, i%40 == 0)
		}
		p.Frame(ms)
	}
}

func TestRibbonAllocationBudget(t *testing.T) {
	// Allow compiler and architecture variation while catching a return to
	// computing both full offset curves for every vertex.
	for _, makePlayer := range []func() *Player{Shuffle, func() *Player {
		p, err := New("shuffle")
		if err != nil {
			t.Fatal(err)
		}
		return p
	}} {
		p := makePlayer()
		p.Hover(0, true)
		ms := 0.
		allocations := testing.AllocsPerRun(10, func() { ms += 16; p.Frame(ms) })
		if allocations > 15000 {
			t.Fatalf("shuffle allocated %.0f objects per frame, check ribbon generation", allocations)
		}
	}
}
