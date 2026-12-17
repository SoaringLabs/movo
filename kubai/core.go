package kubai

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/binary"
	"encoding/json"
	"io"
	"regexp"
	"strings"
	"sync"
)

//go:embed catalog.bin
var bundle []byte

type meta struct {
	Tone        string
	Base, Badge int
	Off         bool
	Names       map[string]int
	Sync        [][3]int
	Targets     A
}

type group struct {
	mu     sync.Mutex
	Meta   map[string]*meta
	Data   map[string]string
	global M
	defs   A
}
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
	g := decode(programs[loc[0] : loc[0]+loc[1]])
	if len(cache.recent) < 4 {
		cache.recent = append(cache.recent, entry{})
	}
	copy(cache.recent[1:], cache.recent)
	cache.recent[0] = entry{loc, g}
	return g
}
func decode(data []byte) *group {
	r, e := gzip.NewReader(bytes.NewReader(data))
	check(e)
	b, e := io.ReadAll(r)
	check(e)
	check(r.Close())
	var assets struct {
		Root *N
		Meta map[string]*meta
		Data map[string]string
	}
	check(json.Unmarshal(b, &assets))
	global := M{}
	evaluate(assets.Root, global)
	return &group{Meta: assets.Meta, Data: assets.Data, global: global, defs: *global["defs"].(*A)}
}
func evaluate(root *N, global M) {
	s := sub(nil)
	s.m = M{"Object": M{}, "globalThis": global, "Math": M{"PI": 3.141592653589793, "SQRT1_2": 0.7071067811865476}, "Symbol": M{}, "Array": M{}}
	s.ev(root)

}

type element struct {
	attrs map[string]string
	index int
	p     *icon
}

func (e *element) set(k, v string) {
	old, ok := e.attrs[k]
	if (ok && old == v) || (!ok && v == "@remove") {
		return
	}
	if v == "@remove" {
		delete(e.attrs, k)
	} else {
		e.attrs[k] = v
	}
	p := e.p
	x := p.chunks[e.index]
	key := " " + k + "=\""
	j := strings.Index(x, key)
	if j >= 0 {
		end := j + len(key)
		end += strings.IndexByte(x[end:], '"') + 1
		x = x[:j] + x[end:]
	}
	if v != "@remove" {
		j = len(x) - 1
		if x[j-1] == '/' {
			j--
		}
		x = x[:j] + key + v + "\"" + x[j:]
	}
	p.chunks[e.index] = x
	p.dirty = true
}

type icon struct {
	g             *group
	m             *meta
	els           []*element
	named         M
	chunks        []string
	svg, initial  string
	cur, from, to any

	on, dirty bool
	state     int
}

var tag = regexp.MustCompile("<[a-zA-Z][^>]*>")
var attr = regexp.MustCompile(` ([\w:-]+)="([^"]*)"`)

func (theme Theme) create(n string) *icon {
	assets := load(index[n])
	return newIcon(assets.Meta[n], theme.paint(n, assets), assets)
}
func newIcon(m *meta, s string, assets *group) *icon {
	p := &icon{g: assets, m: m, named: M{}, svg: s, initial: s, cur: interp(nil, m.Targets[0], 0)}
	j := 0
	for _, x := range tag.FindAllStringIndex(s, -1) {
		raw := s[x[0]:x[1]]
		p.chunks = append(p.chunks, s[j:x[0]], raw)
		el := &element{map[string]string{}, len(p.chunks) - 1, p}
		for _, a := range attr.FindAllStringSubmatch(raw, -1) {
			el.attrs[a[1]] = a[2]
		}
		p.els = append(p.els, el)
		j = x[1]
	}
	p.chunks = append(p.chunks, s[j:])
	for k, i := range m.Names {
		p.named[k] = p.els[i]
	}
	return p
}
func interp(a, b any, t float64) any {
	switch v := b.(type) {
	case float64:
		if u, ok := a.(float64); ok {
			return u + float64((v-u)*t)
		}
	case M:
		r := M{}
		o, _ := a.(M)
		for k, x := range v {
			r[k] = interp(o[k], x, t)
		}
		return r
	case A:
		r := make(A, len(v))
		o, _ := a.(*A)
		for i, x := range v {
			var y any
			if o != nil && i < len(*o) {
				y = (*o)[i]
			}
			r[i] = interp(y, x, t)
		}
		return &r
	}
	return b
}
func (p *icon) Reset() string {
	if p.from != nil {
		fresh := newIcon(p.m, p.initial, p.g)
		*p = *fresh
		for _, el := range p.els {
			el.p = p
		}
	}
	return p.svg
}
func (p *icon) Begin(hover, active bool) {
	p.on = hover
	if active {
		p.state = 2
	} else if p.state == 2 {
		p.state = 4
	}
	i := p.state
	if hover {
		i++
	}
	p.from = p.cur
	p.to = p.m.Targets[i]
}
func (p *icon) Draw(u float64) string {
	p.g.mu.Lock()
	defer p.g.mu.Unlock()
	e := num(run(p.g.global["ease"], u))
	p.cur = interp(p.from, p.to, e)
	p.g.global["kubai-icons.phase"] = M{"out": !p.on, "e": e}
	draw := func(i int, a any) { run(get(p.g.defs[i], "draw"), a, p.named, M{}) }
	draw(p.m.Base, p.cur)
	if p.m.Badge >= 0 {
		kb := get(p.cur, "kb")
		draw(p.m.Badge, kb)
		if !p.m.Off {
			v := get(kb, "s")
			if !truth(v) {
				v = 1.
			}
			p.named["kbK"].(*element).set("r", number(round(6.4*num(v))))
		}
	}
	for _, x := range p.m.Sync {
		a, b := p.els[x[0]], p.els[x[1]]
		b.set("d", a.attrs["d"])
		if x[2] == 1 {
			v, ok := a.attrs["transform"]
			if !ok {
				v = "@remove"
			}
			b.set("transform", v)
		}
	}
	if p.dirty {
		p.svg = strings.Join(p.chunks, "")
		p.dirty = false
	}
	return p.svg
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}
