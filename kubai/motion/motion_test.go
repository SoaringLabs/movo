package motion_test

import (
	"encoding/xml"
	"io"
	"math"
	"strings"
	"sync"
	"testing"

	"github.com/SoaringLabs/movo/kubai"
	data "github.com/SoaringLabs/movo/kubai/internal/motiondata"
	"github.com/SoaringLabs/movo/kubai/motion"
)

func TestPose(t *testing.T) {
	for name, makePose := range map[string]func() *motion.Pose{"search": data.Search, "bell-plus": data.BellPlus, "bookmark": data.Bookmark, "wifi-off": data.WifiOff, "shuffle": data.Shuffle} {
		t.Run(name, func(t *testing.T) {
			p := makePose()
			ref, err := kubai.New(name)
			if err != nil {
				t.Fatal(err)
			}
			now := 0.
			p.Sample(.7)
			compare(t, p, ref.Frame(now))
			for _, event := range []struct {
				h, a bool
				ms   float64
			}{{true, false, 125}, {false, false, 66}, {true, true, 460}, {false, true, 75}, {false, false, 460}} {
				p.Begin(event.h, event.a)
				compare(t, p, ref.Frame(now))
				ref.Hover(now, event.h)
				ref.Active(now, event.a)
				p.Sample(event.ms / 460)
				now += event.ms
				compare(t, p, ref.Frame(now))
			}
		})
	}
}

func compare(t *testing.T, p *motion.Pose, svg string) {
	t.Helper()
	d := xml.NewDecoder(strings.NewReader(svg))
	for {
		tok, err := d.Token()
		if err == io.EOF {
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		el, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		attrs := map[string]string{}
		for _, a := range el.Attr {
			attrs[a.Name.Local] = a.Value
		}
		id := attrs["data-n"]
		if id == "" {
			continue
		}
		for _, k := range strings.Fields("d transform r cx cy opacity stroke-dashoffset stroke-dasharray y stroke-width") {
			want, exists := attrs[k]
			if got, ok := p.Attr(id, k); got != want || ok != exists {
				t.Fatalf("%s.%s = %q (%v), want %q (%v)", id, k, got, ok, want, exists)
			}
		}
	}
}

func TestHostEasing(t *testing.T) {
	a, b := data.Search(), data.Search()
	read := func(p *motion.Pose) string {
		s, ok := p.Attr("lens", "transform")
		if !ok {
			t.Fatal("missing lens")
		}
		return s
	}
	rest := read(a)
	a.Begin(true, false)
	a.SampleEased(-1)
	if read(a) != rest {
		t.Fatal("negative progress")
	}
	a.SampleEased(.5)
	b.Begin(true, false)
	b.Sample(.5)
	if read(a) == read(b) || read(a) == rest {
		t.Fatal("host easing ignored")
	}
	a.SampleEased(2)
	b.Sample(1)
	if read(a) != read(b) {
		t.Fatal("endpoint mismatch")
	}
	if _, ok := a.Number("lens", "transform"); ok {
		t.Fatal("transform parsed as scalar")
	}
	if _, ok := a.Attr("missing", "x"); ok {
		t.Fatal("unknown name")
	}
	if n, ok := data.BellPlus().Number("kbK", "cx"); !ok || n != 22.6 {
		t.Fatal(n, ok)
	}
	for _, v := range []float64{math.NaN(), math.Inf(-1), math.Inf(1)} {
		func() {
			defer func() {
				if recover() == nil {
					t.Fatal("accepted nonfinite input")
				}
			}()
			a.Sample(v)
		}()
	}
}

func TestIndependentPoses(t *testing.T) {
	var wg sync.WaitGroup
	for i := range 12 {
		wg.Go(func() {
			a, b := data.BellPlus(), data.BellPlus()
			before, _ := b.Attr("bell", "transform")
			a.Begin(true, false)
			a.Sample(float64(i+1) / 20)
			if after, _ := b.Attr("bell", "transform"); after != before {
				t.Error("shared attributes")
			}
		})
	}
	wg.Wait()
}

// Measure host-driven sampling separately from SVG assembly and rendering.
func BenchmarkSampleEased(b *testing.B) {
	for _, tc := range []struct {
		name    string
		newPose func() *motion.Pose
	}{
		{"Search", data.Search},
		{"BellPlus", data.BellPlus},
		{"Shuffle", data.Shuffle},
	} {
		b.Run(tc.name, func(b *testing.B) {
			p := tc.newPose()
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if i%20 == 0 {
					p.Begin(i%40 == 0, false)
				}
				p.SampleEased(float64(i%20) / 20)
			}
		})
	}
}
