// Run with scripts/check-motion.py. The test registry exists only in a temporary directory.
package motiondata

import (
	"compress/gzip"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func TestMotion(t *testing.T) {
	for hz, want := range map[string]int{"30": 323222, "47": 497512} {
		t.Run(hz, func(t *testing.T) {
			t.Parallel()
			f, err := os.Open(os.Getenv("MOVO_TRACES") + "/" + hz + ".json.gz")
			check(err)
			defer f.Close()
			r, err := gzip.NewReader(f)
			check(err)
			defer r.Close()
			d := json.NewDecoder(r)
			_, err = d.Token()
			check(err)
			seen := map[[2]string]bool{}
			names := map[string]bool{}
			count := 0
			for d.More() {
				var row []any
				check(d.Decode(&row))
				name, scenario := row[0].(string), row[1].(string)
				key := [2]string{name, scenario}
				if seen[key] || factories[name] == nil {
					t.Fatal(key)
				}
				seen[key], names[name] = true, true
				pose := factories[name]()
				var hover, active, running bool
				var start float64
				for i, frame := range row[2].([]any) {
					a := frame.([]any)
					ms := a[0].(float64)
					if running {
						u := (ms - start) / 460
						pose.Sample(u)
						running = u < 1
					}
					// Use the same ordered hash as SVG replay, with only the named fields.
					var b strings.Builder
					for _, id := range elements[name] {
						b.WriteString(`<g data-n="` + id + `"`)
						for _, attr := range motionFields {
							if v, ok := pose.Attr(id, attr); ok {
								b.WriteString(" " + attr + `="` + v + `"`)
							}
						}
						b.WriteString("/>")
					}
					if got := hash(b.String()); got != a[1] {
						t.Fatalf("%s %s frame %d got %s want %s", name, scenario, i, got, a[1])
					}
					count++
					h, v := hover, active
					switch a[2].(float64) {
					case 0:
					case 1:
						h = true
					case 2:
						h = false
					case 3:
						v = true
					case 4:
						v = false
					default:
						t.Fatal("unknown event")
					}
					if hover != h || active != v {
						hover, active, start, running = h, v, ms, true
						pose.Begin(h, v)
					}
				}
			}
			if count != want || len(names) != len(factories) {
				t.Fatal(count, len(names))
			}
			t.Log(count, "frames", len(names), "icons")
		})
	}
}
