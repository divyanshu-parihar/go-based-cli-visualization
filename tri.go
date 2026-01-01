package main

import "fmt"

func NewTri(screenWidth, screenHeight, x, y, rectWidth, rectHeight int64) Visualizer {
	points := make(map[string]bool)
	for i := x; i < x+rectWidth; i++ {
		for j := y; j < y+rectHeight; j++ {
			index := fmt.Sprintf("%v %v", i, j)
			points[index] = true
		}
	}
	return VizNew(screenHeight, screenHeight, points)
}
