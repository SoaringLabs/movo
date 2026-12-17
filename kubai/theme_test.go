package kubai

import (
	"bufio"
	"crypto/sha256"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestTheme(t *testing.T) {
	for _, s := range []string{"", "semantic", "#fff", "#xyzxyz", "1234567", "#12345678"} {
		if _, err := ParseTheme(s, ""); err == nil {
			t.Fatal("accepted", s)
		}
	}
	if _, err := ParseTheme("#123456", "blue"); err == nil {
		t.Fatal("accepted badge")
	}
	original := CameraPlus().Frame(0)
	theme := Accent("#8654ec").Soft().BadgeColor("#FF942E")
	p := theme.CameraPlus()
	q, err := theme.New("camera-plus")
	if err != nil {
		t.Fatal(err)
	}
	start := p.Frame(0)
	if start == original || !strings.Contains(start, "ki-camera-plus-soft") || start == theme.BadgeColor("#00FF00").CameraPlus().Frame(0) {
		t.Fatal("missing theme")
	}
	for _, v := range []*Player{p, q} {
		v.Hover(0, true)
	}
	for _, ms := range []float64{0, 150, 300, 460} {
		if p.Frame(ms) != q.Frame(ms) {
			t.Fatal("static/dynamic mismatch", ms)
		}
	}
	p.Reset()
	if p.Frame(0) != start || CameraPlus().Frame(0) != original {
		t.Fatal("style leaked")
	}
}

func TestThemeReference(t *testing.T) {
	path := os.Getenv("MOVO_THEME_REFERENCE")
	if path == "" {
		path = "testdata/themes.sha256"
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	scan := bufio.NewScanner(f)
	themes := []Theme{{}, Accent("#8654EC"), Accent("#13A7C1").Soft().BadgeColor("#FF942E"), Accent("#E95199").BadgeColor("semantic")}
	seen := map[string]int{}
	for scan.Scan() {
		name, digest, ok := strings.Cut(scan.Text(), " ")
		i := seen[name]
		if !ok || constructors[name] == nil || i >= len(themes) {
			t.Fatal("invalid reference", name)
		}
		p, err := themes[i].New(name)
		if err != nil {
			t.Fatal(err)
		}
		if got := fmt.Sprintf("%x", sha256.Sum256([]byte(p.Frame(0)))); got != digest {
			t.Fatalf("%s palette %d (%+v): got %s, want %s", name, i, themes[i], got, digest)
		}
		seen[name]++
	}
	if scan.Err() != nil {
		t.Fatal(scan.Err())
	}
	if len(constructors) != 3166 {
		t.Fatalf("unexpected catalog size %d", len(constructors))
	}
	for name := range constructors {
		if seen[name] != len(themes) {
			t.Fatalf("%s: found %d of %d palettes", name, seen[name], len(themes))
		}
	}
}

// Independent fillTemplate outputs from the pinned upstream snapshot.
func TestThemeGoldens(t *testing.T) {
	for _, tc := range []struct {
		p    *Player
		want string
	}{
		{Ambulance(), "12774727570802dfc2ad2606a8e65bcb25f1f68bfce4858777d24cf3865de8dc"},
		{Accent("#13A7C1").Soft().Ambulance(), "16bebd89717b74df6c0865558d9785887dfaa59afe0e100962697985f73b4095"},
		{Accent("#13A7C1").Soft().BadgeColor("#FF942E").CameraPlus(), "82066985645dc56c1440301a9103c96ce3e07747b75100a78fc741b25ae157f5"},
		{Accent("#E95199").BadgeColor("semantic").CameraPlus(), "2dce1514054a648211911ed18e73ceba7e4e4ea73d990c7af12475fbb225b180"},
	} {
		if got := fmt.Sprintf("%x", sha256.Sum256([]byte(tc.p.Frame(0)))); got != tc.want {
			t.Fatalf("got %s, want %s", got, tc.want)
		}
	}
}

func TestInvalidLookupAndColors(t *testing.T) {
	for _, name := range []string{"", "Camera", "camera ", "camera\x00", "../camera", "\xff"} {
		for _, lookup := range []func(string) (*Player, error){New, Accent("#abcdef").New} {
			if p, err := lookup(name); p != nil || err == nil {
				t.Fatalf("accepted %q", name)
			}
		}
	}
	for _, bad := range []string{"#abc", "#11223344", "#12345g", " #123456", "#00000\x00", "Semantic"} {
		if _, err := ParseTheme("#000000", bad); err == nil {
			t.Fatal(bad)
		}
		for _, makeTheme := range []func(){func() { Accent(bad) }, func() { Theme{}.BadgeColor(bad) }} {
			func() {
				defer func() {
					if recover() == nil {
						t.Fatalf("accepted %q", bad)
					}
				}()
				makeTheme()
			}()
		}
	}
	theme, err := ParseTheme("#000000", "#FFFFFF")
	if err != nil || theme.BadgeColor("") != Accent("#000000") {
		t.Fatal("badge reset", err)
	}
}
