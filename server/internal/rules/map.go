package rules

import (
	"math"
	"math/rand/v2"
)

const (
	mapSize = 3600
	rocks   = 60
	bushes  = 55
	spots   = 34

	minRockRadius = 45
	maxRockRadius = 110
	minBushRadius = 60
	maxBushRadius = 95

	// CrateRadius is the size of a crate, also of one that somebody wears.
	CrateRadius = 42

	// passage is the least space between two solid things, or one and the edge: a player
	// always fits through, so nobody gets stuck.
	passage = 2*PlayerRadius + 20
)

// Map is the ground that never changes, and the crates that stand on it right now.
type Map struct {
	Size   float64 // it is a square
	Rocks  []Circle
	Bushes []Circle
	// Spots are where crates may stand.
	Spots []Circle
	// Crates is for its owner to change.
	Crates []Place

	// Everything that was ever there.
	allRocks, allBushes []Circle
}

type Circle struct {
	Place

	Radius float64
}

// NewMap makes the same map from the same seed everywhere, so the seed is all that has to
// travel. Seed 0 is an empty map, for measurements.
func NewMap(seed uint32) *Map {
	m := &Map{Size: mapSize}
	if seed == 0 {
		return m
	}
	rng := rand.New(rand.NewPCG(uint64(seed), 0)) //nolint:gosec // a map is no secret
	solid := make([]Circle, 0, rocks+spots)
	scatter := func(count int, smallest, largest, space float64) []Circle {
		placed := make([]Circle, 0, count)
		for len(placed) < count {
			radius := smallest + rng.Float64()*(largest-smallest)
			margin := radius + space
			at := Place{margin + rng.Float64()*(m.Size-2*margin), margin + rng.Float64()*(m.Size-2*margin)}
			if free(solid, at, margin) && free(placed, at, margin) {
				placed = append(placed, Circle{at, radius})
			}
		}
		return placed
	}
	m.Rocks = scatter(rocks, minRockRadius, maxRockRadius, passage)
	solid = append(solid, m.Rocks...)
	m.Spots = scatter(spots, CrateRadius, CrateRadius, passage)
	solid = append(solid, m.Spots...)
	m.Bushes = scatter(bushes, minBushRadius, maxBushRadius, 0)
	m.allRocks, m.allBushes = m.Rocks, m.Bushes
	return m
}

// Tune takes away what the tuning does not want, or brings it back.
func (m *Map) Tune(t *Tuning) {
	m.Rocks, m.Bushes = m.allRocks, m.allBushes
	if t.Flat {
		m.Rocks = nil
	}
	if t.Bare {
		m.Bushes = nil
	}
}

func free(circles []Circle, at Place, distance float64) bool {
	for _, c := range circles {
		if at.Distance(c.Place) < c.Radius+distance {
			return false
		}
	}
	return true
}

// Free tells whether no rock or crate is within distance.
func (m *Map) Free(at Place, distance float64) bool {
	for _, c := range m.Crates {
		if at.Distance(c) < CrateRadius+distance {
			return false
		}
	}
	return free(m.Rocks, at, distance)
}

// InBush tells whether a place is well inside a bush.
func (m *Map) InBush(at Place) bool {
	for _, b := range m.Bushes {
		if at.Distance(b.Place) < b.Radius {
			return true
		}
	}
	return false
}

// PushOut returns the nearest place where something of that size can stand.
func (m *Map) PushOut(at Place, radius float64) Place {
	for _, c := range m.Crates {
		at = away(at, radius, Circle{c, CrateRadius})
	}
	// Rocks come last because they are the ones that nobody may enter.
	for _, r := range m.Rocks {
		at = away(at, radius, r)
	}
	at.X = max(radius, min(at.X, m.Size-radius))
	at.Y = max(radius, min(at.Y, m.Size-radius))
	return at
}

func away(at Place, radius float64, from Circle) Place {
	dx, dy := at.X-from.X, at.Y-from.Y
	reach := from.Radius + radius
	if math.Abs(dx) >= reach || math.Abs(dy) >= reach {
		return at
	}
	if d := math.Hypot(dx, dy); d < reach && d > 0 {
		return Place{from.X + dx/d*reach, from.Y + dy/d*reach}
	}
	return at
}

// firstRock finds the first rock on a step, and at which part of the step it is met. That
// part is more than 1 if there is none.
func (m *Map) firstRock(from Place, stepX, stepY float64) (first Circle, at float64) {
	at = never
	for _, r := range m.Rocks {
		if t := Meets(from, stepX, stepY, r); t < at {
			first, at = r, t
		}
	}
	return first, at
}

const never = 2

// Meets returns at which part of a step a circle is met: 0 at its start, 1 at its end, and
// more if never. Something that is leaving the circle does not meet it.
func Meets(from Place, stepX, stepY float64, c Circle) float64 {
	dx, dy := from.X-c.X, from.Y-c.Y
	along := dx*stepX + dy*stepY
	if along >= 0 {
		return never
	}
	outside := dx*dx + dy*dy - c.Radius*c.Radius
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
