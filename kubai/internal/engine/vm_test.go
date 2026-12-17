package engine

import "testing"

func TestCapturedBindingAcrossScopeGrowth(t *testing.T) {
	outer := sub(nil)
	x := &N{T: "Identifier", N: "x"}
	outer.bind(x, 1., true)
	getter := outer.ev(&N{T: "ArrowFunctionExpression", C: []*N{x}})
	inner := sub(outer)
	inner.bind(x, 2., false)
	if got := run(getter); got != 2. {
		t.Fatalf("captured assignment before growth = %v", got)
	}
	for _, name := range []string{"a", "b", "c", "d", "e", "f"} {
		outer.bind(&N{T: "Identifier", N: name}, name, true)
	}
	inner.bind(x, 3., false)
	if got := run(getter); got != 3. {
		t.Fatalf("captured assignment after growth = %v", got)
	}
	inner.bind(x, nil, true)
	if got := inner.ev(x); got != nil {
		t.Fatalf("nil binding did not shadow parent: %v", got)
	}
	inner.bind(x, 4., false)
	inner.bind(x, 5., true)
	if inner.ev(x) != 5. || run(getter) != 3. {
		t.Fatal("local assignment or redeclaration changed the wrong binding")
	}
}

func TestInterpolationPreservesInterruptedPose(t *testing.T) {
	from := M{"xy": &A{0., 4.}}
	to := M{"xy": A{8., 12.}}
	mid := interp(from, to, .5).(M)
	back := interp(mid, M{"xy": A{0., 4.}}, .5).(M)
	if (*back["xy"].(*A))[0] != 2. || (*mid["xy"].(*A))[0] != 4. || (*from["xy"].(*A))[0] != 0. {
		t.Fatal("interruption must start at the last independent pose")
	}
}
