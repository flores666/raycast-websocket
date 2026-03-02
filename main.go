package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	WINDOW_WIDTH  = 900
	WINDOW_HEIGHT = 600
	WINDOW_TITLE  = "WebSocket RayTracing"
)

func main() {
	rl.InitWindow(WINDOW_WIDTH, WINDOW_HEIGHT, WINDOW_TITLE)
	defer rl.CloseWindow()

	rl.SetTargetFPS(60)

	staticCircle := &Circle{
		CenterX: WINDOW_WIDTH / 2,
		CenterY: WINDOW_HEIGHT / 2,
		Radius:  80,
		Color:   rl.White,
	}

	moveableCircle := &Circle{
		CenterX: WINDOW_WIDTH / 4,
		CenterY: WINDOW_HEIGHT / 2,
		Radius:  40,
		Color:   rl.RayWhite,
	}

	for !rl.WindowShouldClose() {
		rl.BeginDrawing()

		rl.ClearBackground(rl.Black)

		moveableCircle.Draw()
		moveableCircle.CastLights(1, 1000)

		staticCircle.Draw()

		rl.EndDrawing()
	}
}
