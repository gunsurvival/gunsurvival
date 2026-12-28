package game

import "github.com/gunsurvival/gunsurvival/server/internal/rules"

// lingerTicks is how long a bullet stays listed after its end. Without it, players would
// never hear of a shot at close range that begins and ends between two snapshots.
const lingerTicks = 12

type BulletID uint32

// Bullet flies the same way on every client, so where and when it began says it all.
type Bullet struct {
	ID    BulletID
	Owner PlayerID
	// X, Y and Angle are what [rules.NewBullet] got.
	X, Y, Angle float64
	Born        uint32 // tick
	// Ended is how many ticks it flew, 0 while it still does.
	Ended uint32

	flying rules.Bullet
	// behind is how old the world was on the shooter's screen. The bullet flies through that
	// world to its end, so what looks like a hit there is one.
	behind uint32
}

func (w *World) shoot(p *Player, behind int) {
	w.nextBullet++
	w.bullets = append(w.bullets, &Bullet{
		ID: w.nextBullet, Owner: p.ID,
		X: p.X, Y: p.Y, Angle: p.Aim,
		Born:   w.tick,
		flying: rules.NewBullet(p.X, p.Y, p.Aim),
		behind: uint32(max(0, min(behind, maxBehind))),
	})
}

func (w *World) stepBullets() {
	left := w.bullets[:0]
	for _, b := range w.bullets {
		age := w.tick - b.Born
		// It was born in this tick at the muzzle, and flies from the next one on.
		if b.Ended == 0 && age > 0 && !w.fly(b) {
			b.Ended = age
		}
		if b.Ended == 0 || age < b.Ended+lingerTicks {
			left = append(left, b)
		}
	}
	clear(w.bullets[len(left):])
	w.bullets = left
}

// fly moves a bullet on by one tick, and tells whether it is still flying.
func (w *World) fly(b *Bullet) bool {
	fromX, fromY := b.flying.X, b.flying.Y
	flying := b.flying.Step(w.Map)
	var hit *Player
	first := 2.0
	for _, p := range w.players {
		if p.ID == b.Owner || p.Health == 0 {
			continue
		}
		at := p.at(w.tick - min(b.behind, w.tick))
		if t := rules.Meets(fromX, fromY, b.flying.X-fromX, b.flying.Y-fromY, at.x, at.y, rules.PlayerRadius); t < first {
			hit, first = p, t
		}
	}
	if hit == nil {
		return flying
	}
	hit.hurt(rules.Revolver.Damage)
	return false
}
