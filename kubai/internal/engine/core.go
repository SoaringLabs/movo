// Package engine interprets trusted Kubai programs for both output formats.
package engine

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/json"
	"io"
	"maps"
	"regexp"
	"strings"
	"sync"
)

type Meta struct {
	Tone        string
	Base, Badge int
	Off         bool
	Names       map[string]int
	Sync        [][3]int
	Targets     A
}

type Group struct {
	mu     sync.Mutex
	Meta   map[string]*Meta
	Data   map[string]string
	global M
	defs   A
}

func Decode(data []byte) *Group {
	r, e := gzip.NewReader(bytes.NewReader(data))
	check(e)
	b, e := io.ReadAll(r)
	check(e)
	check(r.Close())
	var assets struct {
		Root *N
		Meta map[string]*Meta
		Data map[string]string
	}
	check(json.Unmarshal(b, &assets))
	global := M{}
	evaluate(assets.Root, global)
	return &Group{Meta: assets.Meta, Data: assets.Data, global: global, defs: *global["defs"].(*A)}
}

func evaluate(root *N, global M) {
	s := sub(nil)
	s.m = M{"Object": M{}, "globalThis": global, "Math": M{"PI": 3.141592653589793, "SQRT1_2": 0.7071067811865476}, "Symbol": M{}, "Array": M{}}
	s.ev(root)
}

type element struct {
	attrs map[string]string
	index int
	p     *Icon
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
	if p.chunks == nil {
		return
	}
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

type Icon struct {
	g             *Group
	m             *Meta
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

func NewIcon(m *Meta, s string, assets *Group) *Icon {
	p := &Icon{g: assets, m: m, named: M{}, svg: s, initial: s, cur: interp(nil, m.Targets[0], 0)}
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
		r := make(M, len(v))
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

func (p *Icon) Reset() string {
	if p.from != nil {
		fresh := NewIcon(p.m, p.initial, p.g)
		*p = *fresh
		for _, el := range p.els {
			el.p = p
		}
	}
	return p.svg
}

func (p *Icon) Begin(hover, active bool) {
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

func (p *Icon) Draw(u float64) string {
	p.Sample(u, false)
	if p.dirty {
		p.svg = strings.Join(p.chunks, "")
		p.dirty = false
	}
	return p.svg
}

func (p *Icon) Sample(u float64, eased bool) {
	if p.from == nil {
		return
	}
	p.g.mu.Lock()
	defer p.g.mu.Unlock()
	e := u
	if !eased {
		e = num(run(p.g.global["ease"], u))
	}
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
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func Unpack(encoded string, out any) {
	b, err := base64.StdEncoding.DecodeString(encoded)
	check(err)
	r, err := gzip.NewReader(bytes.NewReader(b))
	check(err)
	check(json.NewDecoder(r).Decode(out))
	check(r.Close())
}

func Programs(base, badge string) *Group {
	g := &Group{global: M{}}
	for _, code := range []string{base, badge} {
		if code == "" {
			continue
		}
		var root N
		Unpack(code, &root)
		// Base and badge use separate lexical scopes but share the animation phase.
		evaluate(&root, g.global)
		g.defs = append(g.defs, *g.global["defs"].(*A)...)
	}
	return g
}

// Native data omits markup, paint and SVG-only synchronization nodes.
type Native struct {
	Meta  Meta
	Attrs map[string]map[string]string
}

func (n *Native) Pose(g *Group) *Icon {
	p := &Icon{g: g, m: &n.Meta, named: M{}, cur: interp(nil, n.Meta.Targets[0], 0)}
	for name, attrs := range n.Attrs {
		p.named[name] = &element{attrs: maps.Clone(attrs), p: p}
	}
	return p
}

func (p *Icon) Attr(name, key string) (string, bool) {
	el, ok := p.named[name].(*element)
	if !ok {
		return "", false
	}
	v, ok := el.attrs[key]
	return v, ok
}
