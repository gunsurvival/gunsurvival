package rules

import "math"

// Gun is a kind of gun. Times are in ticks.
type Gun struct {
	Damage      int
	Cooldown    int
	Magazine    int
	Reload      int
	BulletSpeed float64 // units per second
	Life        int     // how long a bullet flies
}

// Revolver is what everyone starts with: slow, but four hits kill.
var Revolver = Gun{Damage: 25, Cooldown: 20, Magazine: 6, Reload: 75, BulletSpeed: 1500, Life: 45}

// MaxLife is the longest any bullet flies.
const MaxLife = 60

// Bullet flies straight and bounces off the first rock it meets.
type Bullet struct {
	X, Y         float64
	stepX, stepY float64
	left         int
	bounced      bool
}

// NewBullet starts at the edge of a player who is at x, y.
func NewBullet(x, y, angle float64) Bullet {
	sin, cos := math.Sincos(angle)
	step := Revolver.BulletSpeed / TickRate
	return Bullet{
		X: x + cos*PlayerRadius, Y: y + sin*PlayerRadius,
		stepX: cos * step, stepY: sin * step, left: Revolver.Life,
	}
}

// Step flies on by one tick, and tells whether the bullet is still there after it.
func (b *Bullet) Step(m *Map) bool {
	if b.left == 0 {
		return false
	}
	b.left--
	rock, t := m.firstRock(b.X, b.Y, b.stepX, b.stepY)
	if t > 1 {
		b.X += b.stepX
		b.Y += b.stepY
		if b.X < 0 || b.Y < 0 || b.X > m.Size || b.Y > m.Size {
			b.left = 0
		}
		return b.left > 0
	}
	// It stops at the rock for the rest of this tick.
	b.X += b.stepX * t
	b.Y += b.stepY * t
	if b.bounced {
		b.left = 0
		return false
	}
	b.bounced = true
	normalX, normalY := (b.X-rock.X)/rock.Radius, (b.Y-rock.Y)/rock.Radius
	into := b.stepX*normalX + b.stepY*normalY
	b.stepX -= 2 * into * normalX
	b.stepY -= 2 * into * normalY
	return b.left > 0
}
