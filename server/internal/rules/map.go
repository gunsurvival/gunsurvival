package rules

import (
	"math"
	"math/rand/v2"
)

const (
	mapSize = 3000
	rocks   = 48

	minRockRadius = 45
	maxRockRadius = 110
	// passage is the least space between two rocks, or a rock and the edge: a player always
	// fits through, so nobody gets stuck.
	passage = 2*PlayerRadius + 20
)

// Map is the ground that never changes.
type Map struct {
	Size  float64 // it is a square
	Rocks []Rock
}

type Rock struct{ X, Y, Radius float64 }

// NewMap makes the same map from the same seed everywhere, so the seed is all that has to
// travel. Seed 0 is an empty map, for measurements.
func NewMap(seed uint32) *Map {
	m := &Map{Size: mapSize}
	if seed == 0 {
		return m
	}
	rng := rand.New(rand.NewPCG(uint64(seed), 0)) //nolint:gosec // a map is no secret
	for len(m.Rocks) < rocks {
		radius := minRockRadius + rng.Float64()*(maxRockRadius-minRockRadius)
		margin := radius + passage
		rock := Rock{
			X: margin + rng.Float64()*(m.Size-2*margin), Y: margin + rng.Float64()*(m.Size-2*margin),
			Radius: radius,
		}
		if m.Free(rock.X, rock.Y, margin) {
			m.Rocks = append(m.Rocks, rock)
		}
	}
	return m
}

// Free tells whether no rock is within distance.
func (m *Map) Free(x, y, distance float64) bool {
	for _, r := range m.Rocks {
		if math.Hypot(x-r.X, y-r.Y) < r.Radius+distance {
			return false
		}
	}
	return true
}

// pushOut returns the nearest place where a player can stand. Rocks are far enough apart
// that a player touches only one.
func (m *Map) pushOut(x, y float64) (freeX, freeY float64) {
	x = max(PlayerRadius, min(x, m.Size-PlayerRadius))
	y = max(PlayerRadius, min(y, m.Size-PlayerRadius))
	for _, r := range m.Rocks {
		dx, dy := x-r.X, y-r.Y
		reach := r.Radius + PlayerRadius
		if math.Abs(dx) >= reach || math.Abs(dy) >= reach {
			continue
		}
		if d := math.Hypot(dx, dy); d < reach && d > 0 {
			return r.X + dx/d*reach, r.Y + dy/d*reach
		}
	}
	return x, y
}

// firstRock finds the first rock on a step from x, y, and at which part of the step it is
// met. That part is more than 1 if there is none.
func (m *Map) firstRock(x, y, stepX, stepY float64) (first Rock, at float64) {
	at = 2
	for _, r := range m.Rocks {
		if t := Meets(x, y, stepX, stepY, r.X, r.Y, r.Radius); t < at {
			first, at = r, t
		}
	}
	return first, at
}

// Meets returns at which part of a step from x, y a circle is met: 0 at its start, 1 at
// its end, and 2 if never. Something that is leaving the circle does not meet it.
func Meets(x, y, stepX, stepY, circleX, circleY, radius float64) float64 {
	const never = 2
	dx, dy := x-circleX, y-circleY
	along := dx*stepX + dy*stepY
	if along >= 0 {
		return never
	}
	outside := dx*dx + dy*dy - radius*radius
	if outside <= 0 {
		return 0
	}
	length := stepX*stepX + stepY*stepY
	root := along*along - length*outside
	if root < 0 {
		return never
	}
	if t := (-along - math.Sqrt(root)) / length; t <= 1 {
		return t
	}
	return never
}
