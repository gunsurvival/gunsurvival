package game

import (
	"math"

	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

const (
	respawnTicks = 3 * rules.TickRate
	protectTicks = 2 * rules.TickRate

	// maxBehind limits lag compensation to 150 ms. With a worse connection you have to aim
	// ahead for the rest, so that others are not hit long after they reached cover.
	maxBehind = 150 * rules.TickRate / 1000

	// Players are spawned away from others: the best of this many places.
	spawnTries = 10
)

type PlayerID uint32

type Player struct {
	rules.Player

	ID PlayerID

	// timer counts down to coming back while dead, and to losing the protection after that.
	timer int
	// trail is where the player was after recent ticks, by tick.
	trail [maxBehind + 1]point
}

type point struct{ x, y float64 }

func (p *Player) remember(tick uint32) { p.trail[tick%uint32(len(p.trail))] = point{p.X, p.Y} }

func (p *Player) at(tick uint32) point { return p.trail[tick%uint32(len(p.trail))] }

// hurt tells whether it killed the player.
func (p *Player) hurt(damage int) bool {
	if p.Health == 0 || p.Protected {
		return false
	}
	p.Health = max(0, p.Health-damage)
	if p.Health > 0 {
		return false
	}
	p.timer = respawnTicks
	return true
}

func (w *World) spawn(p *Player) {
	x, y := w.freePlace()
	p.Player = rules.NewPlayer(x, y)
	p.Protected = true
	p.timer = protectTicks
	for i := range p.trail {
		p.trail[i] = point{x, y}
	}
}

// freePlace is not in a rock, and as far from living players as a few tries find.
func (w *World) freePlace() (x, y float64) {
	if len(w.Map.Rocks) == 0 {
		return w.Map.Size / 2, w.Map.Size / 2
	}
	const edge = 2 * rules.PlayerRadius
	farthest := -1.0
	for range spawnTries {
		tryX := edge + w.rng.Float64()*(w.Map.Size-2*edge)
		tryY := edge + w.rng.Float64()*(w.Map.Size-2*edge)
		if !w.Map.Free(tryX, tryY, rules.PlayerRadius) {
			continue
		}
		if d := w.nearestPlayer(tryX, tryY); d > farthest {
			x, y, farthest = tryX, tryY, d
		}
	}
	if farthest < 0 {
		return w.freePlace() // every try was in a rock
	}
	return x, y
}

func (w *World) nearestPlayer(x, y float64) float64 {
	nearest := 2 * w.Map.Size
	for _, p := range w.players {
		if p.Health > 0 {
			nearest = min(nearest, math.Hypot(x-p.X, y-p.Y))
		}
	}
	return nearest
}
