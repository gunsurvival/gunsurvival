package rules

import "math"

// GunKind is a kind of gun, by its place in the table.
type GunKind int

const (
	NoGun GunKind = iota
	Revolver
	AK47
	Shotgun
	AWP
	Uzi
	Gatling
	Bazooka
	PaintGun
	gunKinds
)

// GunStats are the numbers of a gun. Times are in ticks.
type GunStats struct {
	Damage      int // of each bullet
	Pellets     int // bullets per shot
	Cooldown    int
	Magazine    int
	Reload      int
	Scatter     float64 // radians to each side
	BulletSpeed float64 // units per second
	Life        int     // how long a bullet flies
	Bounces     int     // off rocks
	Pace        float64 // how fast its owner walks: 1 is normal
	Blast       float64 // radius of the explosion at its end
	Paints      bool
	Endless     bool // never runs out of spare ammo
}

const (
	swapTicks = 18

	// MaxLife is the longest any bullet flies.
	MaxLife = 100
	// MaxPellets is the most bullets in one shot.
	MaxPellets = 8
)

var guns = [gunKinds]GunStats{
	NoGun:    {Pace: 1},
	Revolver: {Damage: 25, Pellets: 1, Cooldown: 20, Magazine: 6, Reload: 75, Scatter: 0.02, BulletSpeed: 1500, Life: 45, Bounces: 1, Pace: 1, Endless: true},
	AK47:     {Damage: 15, Pellets: 1, Cooldown: 7, Magazine: 30, Reload: 110, Scatter: 0.06, BulletSpeed: 1700, Life: 45, Bounces: 1, Pace: 0.92},
	Shotgun:  {Damage: 12, Pellets: 8, Cooldown: 48, Magazine: 5, Reload: 130, Scatter: 0.16, BulletSpeed: 1400, Life: 22, Bounces: 1, Pace: 0.95},
	AWP:      {Damage: 90, Pellets: 1, Cooldown: 80, Magazine: 5, Reload: 170, BulletSpeed: 3000, Life: 42, Bounces: 3, Pace: 0.8},
	Uzi:      {Damage: 9, Pellets: 1, Cooldown: 4, Magazine: 25, Reload: 80, Scatter: 0.12, BulletSpeed: 1400, Life: 32, Bounces: 1, Pace: 1.08},
	Gatling:  {Damage: 9, Pellets: 1, Cooldown: 3, Magazine: 120, Reload: 240, Scatter: 0.13, BulletSpeed: 1600, Life: 45, Bounces: 1, Pace: 0.55},
	Bazooka:  {Damage: 85, Pellets: 1, Cooldown: 60, Magazine: 1, Reload: 140, BulletSpeed: 750, Life: 100, Pace: 0.75, Blast: 190},
	PaintGun: {Damage: 4, Pellets: 2, Cooldown: 9, Magazine: 40, Reload: 70, Scatter: 0.14, BulletSpeed: 1000, Life: 40, Pace: 1.05, Paints: true},
}

// Stats of a gun. An unknown one is no gun.
func (k GunKind) Stats() *GunStats {
	if k < 0 || k >= gunKinds {
		return &guns[NoGun]
	}
	return &guns[k]
}

// Bullet flies straight and bounces off rocks as often as its gun allows.
type Bullet struct {
	Place

	stepX, stepY float64
	left         int
	bounces      int
	Bounced      bool
}

// NewBullet starts at the edge of whoever is at that place.
func NewBullet(from Place, angle float64, gun GunKind) Bullet {
	sin, cos := math.Sincos(angle)
	stats := gun.Stats()
	step := stats.BulletSpeed / TickRate
	return Bullet{
		Place: Place{from.X + cos*PlayerRadius, from.Y + sin*PlayerRadius},
		stepX: cos * step, stepY: sin * step, left: stats.Life, bounces: stats.Bounces,
	}
}

// Step flies on by one tick, and tells whether the bullet is still there after it.
func (b *Bullet) Step(m *Map) bool {
	if b.left == 0 {
		return false
	}
	b.left--
	rock, t := m.firstRock(b.Place, b.stepX, b.stepY)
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
	if b.bounces == 0 {
		b.left = 0
		return false
	}
	b.bounces--
	b.Bounced = true
	normalX, normalY := (b.X-rock.X)/rock.Radius, (b.Y-rock.Y)/rock.Radius
	into := b.stepX*normalX + b.stepY*normalY
	b.stepX -= 2 * into * normalX
	b.stepY -= 2 * into * normalY
	return b.left > 0
}
