package shapes

import rl "github.com/gen2brain/raylib-go/raylib"

type Shape interface {
	Intersects(start, end rl.Vector2) *rl.Vector2
}
