package kubai

import (
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"
)

var motionFields = strings.Fields("d transform r cx cy opacity stroke-dashoffset stroke-dasharray y stroke-width")
var nums = regexp.MustCompile(`-?\d*\.?\d+(?:e-?\d+)?`)

func hash(s string) string {
	d := xml.NewDecoder(strings.NewReader(s))
	var rows []string
	for {
		tok, e := d.Token()
		if e == io.EOF {
			break
		}
		check(e)
		el, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		var name string
		for _, a := range el.Attr {
			if a.Name.Local == "data-n" {
				name = a.Value
			}
		}
		if name == "" {
			continue
		}
		var fields []string
		for _, k := range motionFields {
			for _, a := range el.Attr {
				if a.Name.Local == k {
					fields = append(fields, k+"="+nums.ReplaceAllStringFunc(a.Value, func(x string) string {
						v, e := strconv.ParseFloat(x, 64)
						check(e)
						return strconv.FormatFloat(math.Floor(float64(v*100)+.5)/100, 'f', -1, 64)
					}))
				}
			}
		}
		rows = append(rows, name+"|"+strings.Join(fields, ";"))
	}
	h := uint32(2166136261)
	for _, c := range strings.Join(rows, "\n") {
		h = (h ^ uint32(c)) * 16777619
	}
	return fmt.Sprintf("%x", h)
}
