package shapes

import (
	"image/color"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type Circle interface {
	Draw()
	CastLights(thickness int, lightLength int32)
}

type circle struct {
	centerX   int32
	centerY   int32
	radius    float32
	color     color.RGBA
	isVisible bool
	watcher   *Watcher
}

func NewCircle(watcher *Watcher, centerX, centerY int32, radius float32, color color.RGBA) Circle {
	circle := &circle{
		centerX:   centerX,
		centerY:   centerX,
		radius:    radius,
		color:     color,
		watcher:   watcher,
		isVisible: false,
	}

	watcher.Add(circle)

	return circle
}

func (c *circle) Draw() {
	rl.DrawCircle(c.centerX, c.centerY, c.radius, c.color)
	c.isVisible = true
}

func (c *circle) CastLights(thickness int, lightLength int32) {
	for deg := 0; deg < 360; deg++ {
		start := rl.Vector2{
			X: float32(getX(float32(c.centerX), c.radius, deg)),
			Y: float32(getY(float32(c.centerY), c.radius, deg)),
		}

		end := rl.Vector2{
			X: float32(getX(float32(c.centerX), c.radius+float32(lightLength), deg)),
			Y: float32(getY(float32(c.centerY), c.radius+float32(lightLength), deg)),
		}

		pEnd := c.watcher.Intersects(start, end, c)
		if pEnd != nil {
			end = *pEnd
		}

		rl.DrawLineEx(start, end, float32(thickness), rl.Yellow)
	}
}

func (c *circle) Intersects(start, end rl.Vector2) *rl.Vector2 {
	// Segment: P(t) = start + t*(end-start), t in [0,1]
	dx := end.X - start.X
	dy := end.Y - start.Y

	// Circle center assumed in c.pos (adjust if your field names differ)
	fx := start.X - float32(c.centerX)
	fy := start.Y - float32(c.centerY)

	A := dx*dx + dy*dy
	if A == 0 {
		// start == end: treat as a point
		if fx*fx+fy*fy <= c.radius*c.radius {
			p := start
			return &p
		}
		return nil
	}

	B := 2 * (dx*fx + dy*fy)
	C := fx*fx + fy*fy - c.radius*c.radius

	D := B*B - 4*A*C
	if D < 0 {
		return nil // no intersection with infinite line
	}

	sqrtD := float32(math.Sqrt(float64(D)))
	den := 2 * A

	t1 := (-B - sqrtD) / den
	t2 := (-B + sqrtD) / den

	// We need the first intersection along the segment direction: minimal t in [0,1]
	var tHit *float32
	in01 := func(t float32) bool { return t >= 0 && t <= 1 }

	if in01(t1) {
		tHit = &t1
	}
	if in01(t2) {
		if tHit == nil || t2 < *tHit {
			tHit = &t2
		}
	}

	if tHit == nil {
		// (Optional) if you want "already inside" to count as intersecting at start:
		// if fx*fx+fy*fy < c.r*c.r { p := start; return &p }
		return nil
	}

	p := rl.Vector2{
		X: start.X + (*tHit)*dx,
		Y: start.Y + (*tHit)*dy,
	}
	return &p
}

func getY(startY float32, radius float32, deg int) float64 {
	return float64(startY) + float64(radius)*math.Sin(float64(deg))
}

func getX(startX float32, radius float32, deg int) float64 {
	return float64(startX) + float64(radius)*math.Cos(float64(deg))
}
