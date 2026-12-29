package game

import (
	"math"

	"github.com/mlange-42/ark/ecs"

	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

// lingerTicks is how long something short stays listed. Without it, players would never
// hear of a shot at close range that begins and ends between two snapshots.
const lingerTicks = 12

// Bullet flies the same way on every client, so where and when it began says it all.
type Bullet struct {
	ID uint32
	// From and Angle are what [rules.NewBullet] got.
	From  rules.Place
	Angle float64
	By    Blame
	Born  uint32 // tick
	// Fired tells that a player shot it with their own gun, so their client drew it at once.
	Fired bool
	// Ended is how many ticks it flew, 0 while it still does.
	Ended uint32

	flying  rules.Bullet
	hangs   bool // in the air, see timeStop
	shooter ecs.Entity
	hit     ecs.Entity // whom it ended at
	// behind is how old the world was on the shooter's screen. The bullet flies through that
	// world to its end, so what looks like a hit there is one.
	behind uint32
}

// shoot is for whoever is not a player with a gun in their hands.
func (w *World) shoot(shooter ecs.Entity, from rules.Place, angle float64, gun rules.GunKind, by Blame) {
	w.newBullet(shooter, from, angle, gun, by, 0, false)
}

func (w *World) newBullet(shooter ecs.Entity, from rules.Place, angle float64, gun rules.GunKind, by Blame, behind int, fired bool) {
	w.later(func() {
		w.bullet.NewEntity(&Bullet{
			ID: w.newThing().ID, From: from, Angle: angle, By: by, Born: w.tick, Fired: fired,
			flying: rules.NewBullet(from, angle, w.gun(gun)), shooter: shooter,
			behind: uint32(max(0, min(behind, maxBehind))),
		})
	})
}

func (w *World) stepBullets() {
	var flying []ecs.Entity
	for q := w.bullets.Query(); q.Next(); {
		switch b := q.Get(); {
		// It was born in this tick at the muzzle, and flies from the next one on.
		case b.Ended == 0 && b.Born < w.tick:
			flying = append(flying, q.Entity())
		case b.Ended > 0 && w.tick >= b.Born+b.Ended+lingerTicks:
			w.remove(q.Entity())
		default: // just born, or over and still listed
		}
	}
	for _, e := range flying {
		if b := w.bullet.Get(e); !w.hang(b) && !w.fly(b) {
			b.Ended = w.tick - b.Born
			if w.hooked("on_bullet_end") {
				w.hook("on_bullet_end", w.bulletValue(b))
			}
		}
	}
}

// fly moves a bullet on by one tick, and tells whether it is still flying.
func (w *World) fly(b *Bullet) bool {
	from, bounced := b.flying.Place, b.flying.Bounced
	flying := b.flying.Step(w.Map)
	stepX, stepY := b.flying.X-from.X, b.flying.Y-from.Y

	var hit ecs.Entity
	first := 2.0
	stats := w.gun(b.By.Gun)
	for q := w.targets.Query(); q.Next(); {
		at, body, health := q.Get()
		// Nobody hits themselves, unless a rock sends the bullet back.
		if health.Now == 0 || q.Entity() == b.shooter && !bounced {
			continue
		}
		then := *at
		if trail := w.trail.Get(q.Entity()); trail != nil && q.Entity() != b.shooter {
			then = trail.at(w.tick - min(b.behind, w.tick))
		}
		if t := rules.Meets(from, stepX, stepY, rules.Circle{Place: then, Radius: body.Radius + stats.Size}); t < first {
			hit, first = q.Entity(), t
		}
	}

	end := b.flying.Place
	if first <= 1 {
		flying = false
		b.hit = hit
		end = rules.Place{X: from.X + stepX*first, Y: from.Y + stepY*first}
		b.flying.Place = end
	}
	switch {
	case flying:
	case stats.Blast > 0:
		w.explode(end, stats.Blast, stats.Damage, b.By)
	case first <= 1:
		by := b.By
		if bounced && by.Cause == ByBullet {
			by.Cause = ByRicochet
		}
		if p := w.player.Get(hit); p != nil && stats.Paints {
			p.painted = paintedTicks
			w.happen(Splat, end)
		}
		if shot := w.onShot.Get(hit); shot != nil {
			shot.React(w, hit, by)
		}
		w.hurt(hit, stats.Damage, by)
		if length := math.Hypot(stepX, stepY); stats.Knock != 0 && length > 0 {
			w.push(hit, stepX/length*stats.Knock, stepY/length*stats.Knock)
		}
	default: // fell to the ground, or into a rock
	}
	return flying
}
