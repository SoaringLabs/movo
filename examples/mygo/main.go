package main

import (
	"time"

	"github.com/SoaringLabs/movo/kubai"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func main() {
	mygo.App.WhenReady(func() {
		p := kubai.Accent("#8654EC").CameraPlus()
		var start time.Time
		var last string
		var image *ui.SVG
		mygo.NewWindow(mygo.WindowOptions{Title: "Movo · hover the camera", Width: 320, Height: 240, Content: ui.View(func(c *ui.Context) {
			if start.IsZero() {
				start = c.Now()
			}
			ms := float64(c.Now().Sub(start)) / float64(time.Millisecond)
			box := ui.Box(c).Size(120, 120)
			if c.Preferences().ReduceMotion {
				p.Reset()
			} else {
				p.Hover(ms, box.Hovered())
			}
			svg := p.Frame(ms)
			if svg != last {
				image = ui.MustParseSVG([]byte(svg))
				last = svg
			}
			box.Children(func() { ui.Image(c, image).Size(120, 120) })
			if p.Running() {
				c.AnimationFrame()
			}
		})})
	})
	if err := mygo.App.Run(); err != nil {
		panic(err)
	}
}
