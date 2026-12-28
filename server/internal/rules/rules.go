// Package rules holds what the server and the client must compute alike: the map,
// walking, guns and the flight of bullets. The server runs it as it is, and the client as
// WebAssembly (cmd/rules), so that it can show what a key does before the server answers.
//
// Only what decides that belongs here. Damage, deaths and spawning are the server's
// own business, in package game.
package rules

import "math"

const (
	TickRate     = 60
	PlayerRadius = 40
	PlayerSpeed  = 300 // units per second
	MaxHealth    = 100
)

// Input is what a player did during one tick.
type Input struct {
	MoveX, MoveY float64
	Aim          float64
	Shoot        bool
	Reload       bool
}

// Player is everything about a player that their own inputs can change.
type Player struct {
	X, Y   float64
	Aim    float64
	Health int // 0 is dead
	Ammo   int
	// Wait is how many ticks the gun is busy, with the last shot or with reloading.
	Wait      int
	Reloading bool
	// Protected players cannot be hurt. It ends with their first shot.
	Protected bool
}

// NewPlayer is alive and has a full gun.
func NewPlayer(x, y float64) Player {
	return Player{X: x, Y: y, Health: MaxHealth, Ammo: Revolver.Magazine}
}

// Step plays one tick of input, and tells whether the player fired.
func (p *Player) Step(in Input, m *Map) (fired bool) {
	if p.Health == 0 {
		return false
	}
	const distance = float64(PlayerSpeed) / TickRate
	length := max(1, math.Hypot(in.MoveX, in.MoveY))
	p.X, p.Y = m.pushOut(p.X+in.MoveX/length*distance, p.Y+in.MoveY/length*distance)
	p.Aim = in.Aim
	return p.useGun(in)
}

func (p *Player) useGun(in Input) (fired bool) {
	if p.Wait > 0 {
		p.Wait--
	}
	if p.Wait > 0 {
		return false
	}
	gun := Revolver
	if p.Reloading {
		p.Reloading = false
		p.Ammo = gun.Magazine
	}
	switch {
	case p.Ammo == 0, in.Reload && p.Ammo < gun.Magazine:
		p.Reloading = true
		p.Wait = gun.Reload
		return false
	case in.Shoot:
		p.Ammo--
		p.Wait = gun.Cooldown
		p.Protected = false
		return true
	default:
		return false
	}
}
