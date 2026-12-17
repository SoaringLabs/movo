package main

import (
	"time"

	"github.com/SoaringLabs/movo/kubai"
	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
)

func main() { nsgo.Run(root, nsgo.WindowSize(320, 240)) }
func root(cx *core.Scope) core.Node {
	p := kubai.Accent("#8654EC").CameraPlus()
	start := cx.Now()
	millis := func(at time.Time) float64 { return float64(at.Sub(start)) / float64(time.Millisecond) }
	mouse := core.NewSignal(cx, false)
	image := core.NewSignal(cx, core.MustParseSVG([]byte(p.Frame(0))))
	var step func(time.Time)
	var cancel func()
	step = func(at time.Time) {
		image.Set(core.MustParseSVG([]byte(p.Frame(millis(at)))))
		cancel = nil
		if p.Running() {
			cancel = cx.RequestAnimationFrame(step)
		}
	}
	cx.Effect(func() {
		if cancel != nil {
			cancel()
			cancel = nil
		}
		now := cx.Now()
		if cx.Env().ReduceMotion() {
			p.Reset()
		} else {
			p.Hover(millis(now), mouse.Get())
		}
		step(now)
	})
	size := core.Style{Width: core.Pt(120), Height: core.Pt(120)}
	artwork := size
	artwork.PointerEvents = core.PointerEventsNone
	return core.View{Style: size,
		OnMouseEnter: func(core.MouseEvent) { mouse.Set(true) },
		OnMouseLeave: func(core.MouseEvent) { mouse.Set(false) },
		Children:     []core.Node{core.SVGView{SVGFunc: image.Get, Style: artwork}}}
}
