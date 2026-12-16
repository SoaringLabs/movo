package movo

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
			p := create(name)
			p.step(0, 1)
			p.step(107, 0)
			p.step(110, 2)
			p.step(171, 0)
			p.step(172, 1)
			p.step(489, 0)
			p.step(701, 0)
			if p.svg == "" {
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
		var p *icon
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
				p = create(a.N)
			}
			p.step(a.T, 0)
			if got := hash(p.svg); got != a.H {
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
				p.step(a.T, k)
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
