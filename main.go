package main

const SCREEN_WIDTH = 50
const SCREEN_HEIGHT = 50

func main() {
	println("Starting Visualizer...")

	rect := NewRect(SCREEN_WIDTH, SCREEN_HEIGHT, 10, 10, 20, 20)
	rect.Display(rect.rotateRect)
}
