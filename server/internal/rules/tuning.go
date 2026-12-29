package rules

import "math"

// Tuning is every number of these rules that a law may change while the game runs. The
// server sends it to clients as a list of numbers, which the client's copy of this package
// reads again, so nothing in between has to know what is in it.
type Tuning struct {
	Guns [MaxGuns]GunStats

	PlayerSpeed float64 // units per second
	// Slip is how much of the last step goes on in the next: 0 stops at once, 1 never.
	Slip float64
	// Wind blows everybody along, in units per second.
	WindX, WindY float64
	// Steer turns what the movement keys do, in radians.
	Steer float64
	// Flat maps have no rocks, bare ones no bushes.
	Flat, Bare bool
}

// NewTuning is the game as it is without any law.
func NewTuning() Tuning {
	t := Tuning{PlayerSpeed: PlayerSpeed}
	copy(t.Guns[:], guns[:])
	return t
}

// Gun returns the numbers of a gun. An unknown one is no gun.
func (t *Tuning) Gun(k GunKind) *GunStats {
	if k < 0 || k >= MaxGuns || t.Guns[k].Pellets == 0 {
		return &t.Guns[NoGun]
	}
	return &t.Guns[k]
}

// Numbers writes the tuning down, for [Tuning.Read] elsewhere.
func (t *Tuning) Numbers() []float64 {
	c := codec{numbers: make([]float64, 0, MaxGuns*24)}
	c.tuning(t)
	return c.numbers
}

// Read takes over what Numbers wrote. Anything missing is 0.
func (t *Tuning) Read(numbers []float64) {
	c := codec{numbers: numbers, reading: true}
	c.tuning(t)
}

// codec goes over all values in one order, to write or to read them.
type codec struct {
	numbers []float64
	at      int
	reading bool
}

func (c *codec) tuning(t *Tuning) {
	c.number(&t.PlayerSpeed)
	c.number(&t.Slip)
	c.number(&t.WindX)
	c.number(&t.WindY)
	c.number(&t.Steer)
	c.flag(&t.Flat)
	c.flag(&t.Bare)
	for i := range t.Guns {
		g := &t.Guns[i]
		for _, count := range [...]*int{&g.Damage, &g.Pellets, &g.Cooldown, &g.Magazine, &g.Reload, &g.Life, &g.Bounces} {
			c.count(count)
		}
		for _, number := range [...]*float64{&g.Scatter, &g.BulletSpeed, &g.Pace, &g.Blast, &g.Curve, &g.Turn, &g.Recoil, &g.Knock, &g.Size} {
			c.number(number)
		}
		for _, flag := range [...]*bool{&g.Paints, &g.Endless, &g.Ghost, &g.Edges, &g.Returns} {
			c.flag(flag)
		}
	}
}

func (c *codec) number(v *float64) {
	if !c.reading {
		c.numbers = append(c.numbers, *v)
		return
	}
	*v = 0
	if c.at < len(c.numbers) {
		*v = c.numbers[c.at]
	}
	c.at++
}

func (c *codec) count(v *int) {
	f := float64(*v)
	c.number(&f)
	*v = int(f)
}

func (c *codec) flag(v *bool) {
	f := 0.0
	if *v {
		f = 1
	}
	c.number(&f)
	*v = f != 0
}

// turned is a direction after turning it.
func turned(x, y, angle float64) (turnedX, turnedY float64) {
	if angle == 0 {
		return x, y // exactly
	}
	sin, cos := math.Sincos(angle)
	return x*cos - y*sin, x*sin + y*cos
}
