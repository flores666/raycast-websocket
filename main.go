package main

import (
	"raycast-websocket/shapes"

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

	watcher := &shapes.Watcher{}

	staticCircle := shapes.NewCircle(
		watcher,
		WINDOW_WIDTH/2,
		WINDOW_HEIGHT/2,
		80,
		rl.White,
	)

	moveableCircle := shapes.NewCircle(
		watcher,
		WINDOW_WIDTH/4,
		WINDOW_HEIGHT/2,
		40,
		rl.RayWhite,
	)

	for !rl.WindowShouldClose() {
		if rl.IsMouseButtonDown(rl.MouseLeftButton) {
			mp := rl.GetMousePosition()

			if moveableCircle.Intersects(mp, mp) != nil {
				moveableCircle.Move(mp.X, mp.Y)
			}
		}

		rl.BeginDrawing()

		rl.ClearBackground(rl.Black)

		moveableCircle.Draw()
		moveableCircle.CastLights(1, 1000)

		staticCircle.Draw()

		rl.EndDrawing()
	}
}
