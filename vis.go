package main

import (
	"fmt"
	"time"
)

type Point struct {
	x   int64
	y   int64
	sym []rune
}

type Visualizer struct {
	width  int64
	height int64
	points map[string]bool
}

func VizNew(width, height int64, points map[string]bool) Visualizer {
	return Visualizer{
		width:  width,
		height: height,
		points: points,
	}
}

func (vis *Visualizer) UpdatePoints(points map[string]bool) {
	fmt.Println("Updating points ..")
	// old points
	vis.points = points
}

func (vis *Visualizer) Display(updateFunc func()) {
	w := vis.width
	h := vis.height

	const FPS = 60
	timer := time.NewTicker(time.Millisecond * 50)
	count := 1
	for {
		<-timer.C
		fmt.Println("Frame:", count)
		updateFunc()
		count++
		fmt.Print("\033[H\033[2J")
		for i := range w {
			for j := range h {

				if vis.points[fmt.Sprintf("%v %v", i, j)] == true {
					fmt.Printf("* ")
				} else {
					fmt.Printf(" ")
				}
			}
			fmt.Println()
		}
		count += 1
	}
}
