package shapes

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type Watcher struct {
	shapes []Shape
}

func (w *Watcher) Add(shape Shape) {
	if len(w.shapes) == 0 {
		w.shapes = make([]Shape, 0, 4)
	}

	w.shapes = append(w.shapes, shape)
}

func (w *Watcher) Intersects(start, end rl.Vector2, ignore Shape) *rl.Vector2 {
	for _, s := range w.shapes {
		if s != ignore {
			if point := s.Intersects(start, end); point != nil {
				return point
			}
		}
	}

	return nil
}
