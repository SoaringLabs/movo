package engine

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

func number(x any) string {
	if s, ok := x.(string); ok {
		return s
	}
	f := x.(float64)
	if f == 0 {
		return "0"
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}
func round(x float64) float64 {
	a := math.Abs(x)
	y := math.Round(a * 1000)
	if math.FMA(a, 1000, .5-y) < 0 {
		y--
	}
	return math.Copysign(y/1000, x)
}

type M = map[string]any
type A = []any
type N struct {
	T, N string
	V    any
	C    []*N
}

// Most calls bind only a handful of parameters. Keep them on the scope
// so closures retain the same bindings without allocating a map per call.
// Larger scopes and the global environment use the map exclusively.
type scope struct {
	names  [3]string
	values [3]any
	count  int
	m      M
	up     *scope
}
type fun struct {
	n *N
	s *scope
}
type flow struct {
	k string
	v any
}

func sub(s *scope) *scope { return &scope{up: s} }
func num(a any) float64 {
	switch v := a.(type) {
	case float64:
		return v
	case string:
		f, _ := strconv.ParseFloat(v, 64)
		return f
	case bool:
		if v {
			return 1
		}
		return 0
	case nil:
		return math.NaN()
	}
	panic(fmt.Sprintf("num %T", a))
}
func truth(a any) bool {
	switch v := a.(type) {
	case nil:
		return false
	case bool:
		return v
	case float64:
		return v != 0 && !math.IsNaN(v)
	case string:
		return v != ""
	}
	return true
}
func get(a any, k string) any {
	switch v := a.(type) {
	case M:
		return v[k]
	case *A:
		if k == "length" {
			return float64(len(*v))
		}
		i, e := strconv.Atoi(k)
		check(e)
		if i >= 0 && i < len(*v) {
			return (*v)[i]
		}
		return nil
	}
	panic(fmt.Sprint("get ", k, " on ", a))
}
func bin(op string, a, b any) any {
	switch op {
	case "===":
		return a == b
	case "!==":
		return a != b
	case "+":
		_, x := a.(string)
		_, y := b.(string)
		if x || y {
			return number(a) + number(b)
		}
	}
	x, y := num(a), num(b)
	switch op {
	case "+":
		return x + y
	case "-":
		return x - y
	case "*":
		return x * y
	case "/":
		return x / y
	case "%":
		return math.Mod(x, y)
	case "**":
		return math.Pow(x, y)
	case "<":
		return x < y
	case ">":
		return x > y
	case "<=":
		return x <= y
	case ">=":
		return x >= y
	case ">>":
		return float64(int(x) >> int(y))
	}
	panic(op)
}
func (s *scope) lookup(k string) (*scope, any) {
	for ; s != nil; s = s.up {
		if s.m != nil {
			if v, ok := s.m[k]; ok {
				return s, v
			}
			continue
		}
		for i := 0; i < s.count; i++ {
			if s.names[i] == k {
				return s, s.values[i]
			}
		}
	}
	panic("missing " + k)
}

func (s *scope) set(k string, v any) {
	if s.m == nil {
		for i := 0; i < s.count; i++ {
			if s.names[i] == k {
				s.values[i] = v
				return
			}
		}
		if s.count < len(s.names) {
			s.names[s.count], s.values[s.count] = k, v
			s.count++
			return
		}
		s.m = make(M, s.count+1)
		for i := 0; i < s.count; i++ {
			s.m[s.names[i]] = s.values[i]
		}
		clear(s.names[:])
		clear(s.values[:])
		s.count = 0
	}
	s.m[k] = v
}

func (s *scope) bind(n *N, a any, decl bool) {
	if n == nil {
		return
	}
	switch n.T {
	case "Identifier":
		if !decl {
			s, _ = s.lookup(n.N)
		}
		s.set(n.N, a)
	case "AssignmentPattern":
		if a == nil {
			a = s.ev(n.C[1])
		}
		s.bind(n.C[0], a, decl)
	case "ArrayPattern":
		for i, x := range n.C {
			if x != nil && x.T == "RestElement" {
				r := (*a.(*A))[i:]
				s.bind(x.C[0], &r, decl)
				break
			}
			if x != nil {
				s.bind(x, get(a, strconv.Itoa(i)), decl)
			}
		}
	case "ObjectPattern":
		for _, x := range n.C {
			s.bind(x.C[0], get(a, x.N), decl)
		}
	case "MemberExpression":
		obj := s.ev(n.C[0])
		k := s.key(n)
		if m, ok := obj.(M); ok {
			m[k] = a
		} else {
			i, e := strconv.Atoi(k)
			check(e)
			ar := obj.(*A)
			for len(*ar) <= i {
				*ar = append(*ar, nil)
			}
			(*ar)[i] = a
		}
	default:
		panic(n.T)
	}
}
func (s *scope) key(n *N) string {
	if len(n.C) > 1 {
		return number(s.ev(n.C[1]))
	}
	return n.N
}
func run(f any, args ...any) any {
	fn := f.(fun)
	s := sub(fn.s)
	c := fn.n.C
	for i, p := range c[1:] {
		if p.T == "RestElement" {
			a := args[min(i, len(args)):]
			s.bind(p.C[0], &a, true)
			break
		}
		var x any
		if i < len(args) {
			x = args[i]
		}
		s.bind(p, x, true)
	}
	v := s.ev(c[0])
	if r, ok := v.(flow); ok {
		return r.v
	}
	return v
}
func (s *scope) args(ns []*N) A {
	a := make(A, 0, len(ns))
	for _, n := range ns {
		if n.T == "SpreadElement" {
			a = append(a, *s.ev(n.C[0]).(*A)...)
		} else {
			a = append(a, s.ev(n))
		}
	}
	return a
}
func (s *scope) ev(n *N) any {
	if n == nil {
		return nil
	}
	c, k := n.C, n.N
	v := func(i int) any { return s.ev(c[i]) }
	switch n.T {
	case "Literal":
		return n.V
	case "Identifier":
		_, value := s.lookup(k)
		return value
	case "Program", "BlockStatement", "VariableDeclaration":
		if n.T == "BlockStatement" {
			s = sub(s)
		}
		for _, x := range c {
			if x.T == "FunctionDeclaration" {
				s.set(x.N, fun{x, s})
			}
		}
		for _, x := range c {
			if z, ok := s.ev(x).(flow); ok {
				return z
			}
		}
	case "FunctionDeclaration":
	case "ArrowFunctionExpression", "FunctionExpression":
		return fun{n, s}
	case "VariableDeclarator":
		s.bind(c[0], v(1), true)
	case "ReturnStatement":
		return flow{"return", v(0)}
	case "BreakStatement":
		return flow{"break", nil}
	case "ContinueStatement":
		return flow{"continue", nil}
	case "MemberExpression":
		return get(v(0), s.key(n))
	case "ArrayExpression":
		a := s.args(c)
		return &a
	case "ObjectExpression":
		m := M{}
		for _, x := range c {
			if x.T == "SpreadElement" {
				src, _ := s.ev(x.C[0]).(M)
				for k, a := range src {
					m[k] = a
				}
			} else {
				m[s.key(x)] = s.ev(x.C[0])
			}
		}
		return m
	case "TemplateLiteral":
		var b strings.Builder
		for i, t := range n.V.(A) {
			b.WriteString(t.(string))
			if i < len(c) {
				b.WriteString(number(v(i)))
			}
		}
		return b.String()
	case "BinaryExpression":
		return bin(k, v(0), v(1))
	case "LogicalExpression":
		a := v(0)
		if k == "&&" && truth(a) || k == "||" && !truth(a) || k == "??" && a == nil {
			return v(1)
		}
		return a
	case "UnaryExpression":
		a := v(0)
		switch k {
		case "!":
			return !truth(a)
		case "-":
			return -num(a)
		case "+":
			return num(a)
		case "void":
			return nil
		case "typeof":
			if _, ok := a.(fun); ok {
				return "function"
			}
			return "number"
		}
		panic(k)
	case "IfStatement", "ConditionalExpression":
		if truth(v(0)) {
			return v(1)
		}
		return v(2)
	case "AssignmentExpression":
		a := v(1)
		if k != "=" {
			a = bin(k[:1], v(0), a)
		}
		s.bind(c[0], a, false)
		return a
	case "UpdateExpression":
		a := v(0)
		s.bind(c[0], num(a)+1, false)
		return a
	case "ForStatement", "WhileStatement":
		s = sub(s)
		j := 0
		if len(c) == 4 {
			v(0)
			j = 1
		}
		for i := 0; truth(v(j)); i++ {
			if i > 10000 {
				panic("loop")
			}
			if z, ok := v(len(c) - 1).(flow); ok {
				if z.k == "return" {
					return z
				}
				if z.k == "break" {
					break
				}
			}
			if j == 1 {
				v(2)
			}
		}
	case "ForInStatement", "ForOfStatement":
		var a A
		if n.T == "ForInStatement" {
			for key := range v(1).(M) {
				a = append(a, key)
			}
		} else {
			a = *v(1).(*A)
		}
		for _, u := range a {
			ss := sub(s)
			ss.bind(c[0], u, true)
			if z, ok := ss.ev(c[2]).(flow); ok {
				if z.k == "return" {
					return z
				}
				if z.k == "break" {
					break
				}
			}
		}
	case "CallExpression":
		if c[0].T == "MemberExpression" {
			return method(s.ev(c[0].C[0]), c[0].N, s.args(c[1:]))
		}
		return run(v(0), s.args(c[1:])...)
	default:
		panic(n.T)
	}
	return nil
}
func method(o any, k string, a A) any {
	n := func(i int) float64 { return num(a[i]) }
	switch k {
	case "for":
		return a[0]
	case "toFixed":
		return round(num(o))
	case "abs":
		return math.Abs(n(0))
	case "cos":
		return math.Cos(n(0))
	case "sin":
		return math.Sin(n(0))
	case "tan":
		return math.Tan(n(0))
	case "acos":
		return math.Acos(n(0))
	case "atan2":
		return math.Atan2(n(0), n(1))
	case "pow":
		return math.Pow(n(0), n(1))
	case "sqrt":
		return math.Sqrt(n(0))
	case "floor":
		return math.Floor(n(0))
	case "sign":
		if n(0) == 0 {
			return 0.
		}
		return math.Copysign(1, n(0))
	case "hypot":
		z := 0.
		for _, v := range a {
			z = math.Hypot(z, num(v))
		}
		return z
	case "max", "min":
		z := n(0)
		for _, v := range a[1:] {
			if k == "max" {
				z = max(z, num(v))
			} else {
				z = min(z, num(v))
			}
		}
		return z
	case "entries":
		var pairs A
		for key, value := range a[0].(M) {
			pairs = append(pairs, &A{key, value})
		}
		return &pairs
	case "fromEntries":
		m := M{}
		for _, pair := range *a[0].(*A) {
			p := *pair.(*A)
			m[p[0].(string)] = p[1]
		}
		return m
	case "isArray":
		_, ok := a[0].(*A)
		return ok
	case "from":
		r := make(A, int(num(get(a[0], "length"))))
		for i := range r {
			r[i] = run(a[1], nil, float64(i))
		}
		return &r
	case "replace":
		rx := regexp.MustCompile(a[0].(string))
		return rx.ReplaceAllStringFunc(o.(string), func(v string) string {
			if u, ok := a[1].(string); ok {
				return u
			}
			var args A
			for _, x := range rx.FindStringSubmatch(v) {
				args = append(args, x)
			}
			return number(run(a[1], args...))
		})
	case "setAttribute", "removeAttribute":
		el := o.(*element)
		v := "@remove"
		if len(a) > 1 {
			v = number(a[1])
		}
		el.set(a[0].(string), v)
		return nil
	}
	ar := o.(*A)
	z := *ar
	switch k {
	case "push":
		*ar = append(z, a...)
		return float64(len(*ar))
	case "unshift":
		*ar = append(a, z...)
		return float64(len(*ar))
	case "pop":
		*ar = z[:len(z)-1]
		return z[len(z)-1]
	case "includes":
		for _, v := range z {
			if v == a[0] {
				return true
			}
		}
		return false
	case "join":
		var b strings.Builder
		for i, v := range z {
			if i != 0 {
				b.WriteString(a[0].(string))
			}
			b.WriteString(number(v))
		}
		return b.String()
	case "sort":
		sort.SliceStable(z, func(i, j int) bool { return num(run(a[0], z[i], z[j])) < 0 })
		return ar
	case "slice":
		i, j := 0, len(z)
		if len(a) > 0 {
			i = int(n(0))
		}
		if len(a) > 1 {
			j = int(n(1))
			if j < 0 {
				j += len(z)
			}
		}
		r := append(A{}, z[i:j]...)
		return &r
	case "reverse":
		for i, j := 0, len(z)-1; i < j; i, j = i+1, j-1 {
			z[i], z[j] = z[j], z[i]
		}
		return ar
	case "reduce":
		i := 0
		var r any
		if len(a) > 1 {
			r = a[1]
		} else {
			i = 1
			r = z[0]
		}
		for ; i < len(z); i++ {
			r = run(a[0], r, z[i], float64(i), ar)
		}
		return r
	case "filter", "map", "forEach", "flatMap":
		r := A{}
		for i, v := range z {
			u := run(a[0], v, float64(i), ar)
			switch k {
			case "filter":
				if truth(u) {
					r = append(r, v)
				}
			case "map":
				r = append(r, u)
			case "flatMap":
				if x, ok := u.(*A); ok {
					r = append(r, *x...)
				} else {
					r = append(r, u)
				}
			}
		}
		return &r
	}
	panic(k)
}
