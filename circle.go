package main

import (
	"image/color"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type Circle struct {
	CenterX int32
	CenterY int32
	Radius  float32
	Color   color.RGBA
}

func (c *Circle) Draw() {
	rl.DrawCircle(c.CenterX, c.CenterY, c.Radius, c.Color)
}

func (c *Circle) CastLights(thickness int, lightLength int32) {
	for deg := 0; deg < 360; deg++ {
		start := rl.Vector2{
			X: float32(getX(float32(c.CenterX), c.Radius, deg)),
			Y: float32(getY(float32(c.CenterY), c.Radius, deg)),
		}

		end := rl.Vector2{
			X: float32(getX(float32(c.CenterX), c.Radius+float32(lightLength), deg)),
			Y: float32(getY(float32(c.CenterY), c.Radius+float32(lightLength), deg)),
		}

		rl.DrawLineEx(start, end, float32(thickness), rl.Yellow)
	}
}

func getY(startY float32, radius float32, deg int) float64 {
	return float64(startY) + float64(radius)*math.Sin(float64(deg))
}

func getX(startX float32, radius float32, deg int) float64 {
	return float64(startX) + float64(radius)*math.Cos(float64(deg))
}
