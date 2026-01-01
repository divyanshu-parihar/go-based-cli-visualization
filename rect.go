package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

type Rect struct {
	Visualizer
	origPoints [][2]float64
	centerX    float64
	centerY    float64
	angle      float64
}

func NewRect(screenWidth, screenHeight, x, y, rectWidth, rectHeight int64) *Rect {
	points := make(map[string]bool)
	var origPoints [][2]float64

	// Calculate center
	cx := float64(x) + float64(rectWidth)/2.0
	cy := float64(y) + float64(rectHeight)/2.0

	for i := x; i < x+rectWidth; i++ {
		for j := y; j < y+rectHeight; j++ {
			index := fmt.Sprintf("%v %v", i, j)
			points[index] = true
			// Store relative point (row, col)
			origPoints = append(origPoints, [2]float64{float64(i) - cx, float64(j) - cy})
		}
	}

	viz := VizNew(screenWidth, screenHeight, points)

	return &Rect{
		Visualizer: viz,
		origPoints: origPoints,
		centerX:    cx,
		centerY:    cy,
		angle:      0,
	}
}

func (r *Rect) rotateRect() {
	points := make(map[string]bool)

	r.angle += 0.1
	cosAngle := math.Cos(r.angle)
	sinAngle := math.Sin(r.angle)

	for _, p := range r.origPoints {
		// p[0] is relX (vertical), p[1] is relY (horizontal)

		newRelX := p[0]*cosAngle - p[1]*sinAngle
		newRelY := p[0]*sinAngle + p[1]*cosAngle

		finalX := int(newRelX + r.centerX)
		finalY := int(newRelY + r.centerY)

		points[fmt.Sprintf("%v %v", finalX, finalY)] = true
	}
	r.UpdatePoints(points)
}

func (viz *Visualizer) moveDownRect() {

	points := make(map[string]bool)

	// update the points
	for index := range viz.points {
		indexes := strings.Split(index, " ")
		x, err := strconv.Atoi(indexes[0])
		if err != nil {
			fmt.Println("Error converting x:", err)
		}
		y, err := strconv.Atoi(indexes[1])
		if err != nil {
			fmt.Println("Error converting y:", err)
		}
		// moving horizontally
		x = (x + 1) % int(viz.width)

		points[fmt.Sprintf("%v %v", x, y)] = true
	}
	viz.UpdatePoints(points)
}
