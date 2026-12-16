package movo

import (
	"compress/gzip"
	"encoding/json"
	"os"
	"sync"
	"testing"
)

// TestFull compares against the independent Web controller. Keep the large
// reference data out of both the runtime and the fast edit/test loop.
func TestFull(t *testing.T) {
	if os.Getenv("MOVO_FULL") != "1" {
		t.Skip("set MOVO_FULL=1 to replay both timelines")
	}
	once.Do(initVM)
	for hz, want := range map[string]int{"30": 322610, "47": 496570} {
		t.Run(hz, func(t *testing.T) {
			f, err := os.Open("testdata/" + hz + ".json.gz")
			check(err)
			defer f.Close()
			r, err := gzip.NewReader(f)
			check(err)
			defer r.Close()
			d := json.NewDecoder(r)
			_, err = d.Token()
			check(err)
			count := 0
			seen := map[string]map[string]bool{}
			for d.More() {
				var row []any
				check(d.Decode(&row))
				name, scenario := row[0].(string), row[1].(string)
				if seen[name] == nil {
					seen[name] = map[string]bool{}
				}
				if seen[name][scenario] {
					t.Fatal("duplicate", name, scenario)
				}
				seen[name][scenario] = true
				p, e := New(name)
				check(e)
				for i, raw := range row[2].([]any) {
					a := raw.([]any)
					ms := a[0].(float64)
					if got := hash(p.Frame(ms)); got != a[1] {
						t.Fatalf("%s %s frame %d got %s want %s", name, scenario, i, got, a[1])
					}
					switch a[2].(float64) {
					case 0:
					case 1:
						p.Hover(ms, true)
					case 2:
						p.Hover(ms, false)
					case 3:
						p.Active(ms, true)
					case 4:
						p.Active(ms, false)
					default:
						t.Fatal("invalid event")
					}
					count++
				}
			}
			_, err = d.Token()
			check(err)
			if count != want || len(seen) != len(index) {
				t.Fatalf("incomplete replay: %d frames, %d names", count, len(seen))
			}
			t.Log(count, "frames", len(seen), "icons")
		})
	}
}

func TestConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for _, name := range []string{"camera", "camera", "folder", "search", "bell", "wifi-off", "heart", "clock"} {
		wg.Go(func() {
			p, err := New(name)
			check(err)
			p.Hover(0, true)
			for i := 0; i < 10; i++ {
				p.Frame(float64(i * 16))
			}
		})
	}
	wg.Wait()
}

func TestEvictionKeepsLivePlayer(t *testing.T) {
	p, err := New("camera")
	check(err)
	p.Hover(0, true)
	locations := map[location]bool{index["camera"]: true}
	for name, loc := range index {
		if locations[loc] {
			continue
		}
		locations[loc] = true
		_, err = New(name)
		check(err)
		if len(locations) == 5 {
			break
		}
	}
	if len(locations) < 5 {
		t.Skip("small catalog")
	}
	if len(cache.recent) != 4 {
		t.Fatal("cache bound")
	}
	q, err := New("camera")
	check(err)
	if p.p.g == q.p.g {
		t.Fatal("old group still cached")
	}
	q.Hover(0, true)
	if p.Frame(230) != q.Frame(230) {
		t.Fatal("pose changed after eviction")
	}
}
