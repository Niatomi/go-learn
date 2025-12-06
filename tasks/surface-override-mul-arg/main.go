// Copyright © 2016 Alan A. A. Donovan & Brian W. Kernighan.
// License: https://creativecommons.org/licenses/by-nc-sa/4.0/

// See page 58.
//!+

// Surface computes an SVG rendering of a 3-D surface function.
package main

import (
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"strconv"
)

const (
	width, height = 600, 320            // canvas size in pixels
	cells         = 100                 // number of grid cells
	xyrange       = 30.0                // axis ranges (-xyrange..+xyrange)
	xyscale       = width / 2 / xyrange // pixels per x or y unit
	zscale        = height * 0.4        // pixels per z unit
	angle         = math.Pi / 6         // angle of x, y axes (=30°)
	baseColor     = 255
)

var sin30, cos30 = math.Sin(angle), math.Cos(angle) // sin(30°), cos(30°)

func f(x, y float64) (float64, bool) {
	r := math.Hypot(x, y) // distance from (0,0)
	var result float64
	result = math.Sin(r) / r

	if math.IsNaN(result) {
		return result, false
	}
	return result, true
}
func corner(i, j int, params map[string]float64) (sx float64, sy float64, z float64) {
	// Find point (x,y) at corner of cell (i,j).
	c := params["cells"]
	x := params["xyrange"] * (float64(i)/c - 0.5)
	y := params["xyrange"] * (float64(j)/c - 0.5)

	// Compute surface height z.
	z, isComputed := f(x, y)
	if !isComputed {
		z = 0
	}

	// Project (x,y,z) isometrically onto 2-D SVG canvas (sx,sy).
	sx = params["width"]/2 + (x-y)*cos30*params["xyscale"]
	sy = params["height"]/2 + (x+y)*sin30*params["xyscale"] - z*params["zscale"]
	return
}

func makeGraph(out io.Writer, params map[string]float64) {
	minZ, maxZ := 0.0, 0.0

	fmt.Fprintf(
		out,
		"<svg xmlns='http://www.w3.org/2000/svg' "+
			"style='stroke: grey; fill: white; stroke-width: 0.7' "+
			"width='%d' height='%d'>",
		int(params["width"]), int(params["height"]),
	)
	for i := 0; i < int(params["cells"]); i++ {
		for j := 0; j < int(params["cells"]); j++ {
			heightSum := 0.0
			ax, ay, z := corner(i+1, j, params)
			heightSum += z
			bx, by, z := corner(i, j, params)
			heightSum += z
			cx, cy, z := corner(i, j+1, params)
			heightSum += z
			dx, dy, z := corner(i+1, j+1, params)
			heightSum += z
			avgHeight := heightSum / 4
			if minZ > avgHeight {
				minZ = avgHeight
			}
			if maxZ < avgHeight {
				maxZ = avgHeight
			}

			deltaMin, deltaMax := math.Abs(minZ-avgHeight), math.Abs(maxZ-avgHeight)
			var polyColor uint = 255
			if deltaMin > deltaMax {
				polyColor = 16711680 - uint(deltaMax)
			}
			fmt.Fprintf(
				out,
				"<polygon points='%g,%g %g,%g %g,%g %g,%g' "+
					"style='fill: #%06x'"+
					"/>\n",
				ax, ay, bx, by, cx, cy, dx, dy, polyColor,
			)
		}
	}
	out.Write(([]byte)("</svg>"))
}

func main() {
	defaultParams := map[string]float64{
		"width":     width,
		"cells":     cells,
		"height":    height,
		"xyrange":   xyrange,
		"xyscale":   xyscale,
		"zscale":    zscale,
		"angle":     angle,
		"baseColor": baseColor,
	}
	if len(os.Args) > 1 && os.Args[1] == "web" {
		//!+http
		handler := func(w http.ResponseWriter, r *http.Request) {
			reqStruct := defaultParams
			for key := range defaultParams {
				prob := r.URL.Query().Get(key)
				if prob != "" {
					parsed, err := strconv.ParseFloat(prob, 64)
					if err != nil {
						w.WriteHeader(400)
						return
					}
					reqStruct[key] = parsed
				}
			}
			w.Header().Set("Content-Type", "image/svg+xml")
			makeGraph(w, reqStruct)
		}
		http.HandleFunc("/", handler)
		//!-http
		log.Fatal(http.ListenAndServe("localhost:8000", nil))
		return
	}
	//!+main
	makeGraph(os.Stdout, defaultParams)
}

//!-
