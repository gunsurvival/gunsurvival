package law

import (
	"fmt"
	"math"
	"strings"

	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

// knob is a number that laws may set, in the units that people think in.
type knob[T any] struct {
	name     string
	min, max float64
	doc      string
	get      func(*T) float64
	set      func(*T, float64)
}

// gun is what the settings of a gun are about.
type gun struct {
	*rules.GunStats

	look *GunLook
}

const second = rules.TickRate

func seconds(ticks int) float64    { return float64(ticks) / second }
func ticks(seconds float64) int    { return int(math.Round(seconds * second)) }
func degrees(r float64) float64    { return math.Round(r * 180 / math.Pi) }
func radians(deg float64) float64  { return deg * math.Pi / 180 }
func flag(b bool) float64          { return map[bool]float64{true: 1}[b] }
func whole(v float64) int          { return int(math.Round(v)) }
func atLeastOneTick(s float64) int { return max(1, ticks(s)) }

var worldKnobs = []knob[Book]{
	{"player_speed", 40, 1200, "units per second; a player is 80 wide, the screen 1600", func(b *Book) float64 { return b.PlayerSpeed }, func(b *Book, v float64) { b.PlayerSpeed = v }},
	{"slip", 0, 0.985, "0 stops at once, 0.95 is ice", func(b *Book) float64 { return b.Slip }, func(b *Book, v float64) { b.Slip = v }},
	{"wind_x", -400, 400, "blows every player to the right, units per second", func(b *Book) float64 { return b.WindX }, func(b *Book, v float64) { b.WindX = v }},
	{"wind_y", -400, 400, "blows every player down", func(b *Book) float64 { return b.WindY }, func(b *Book, v float64) { b.WindY = v }},
	{"steer", -180, 180, "degrees that the movement keys are turned by: 180 is reversed controls", func(b *Book) float64 { return degrees(b.Steer) }, func(b *Book, v float64) { b.Steer = radians(v) }},
	{"rocks", 0, 1, "0 removes all rocks", func(b *Book) float64 { return flag(!b.Flat) }, func(b *Book, v float64) { b.Flat = v == 0 }},
	{"bushes", 0, 1, "0 removes all bushes", func(b *Book) float64 { return flag(!b.Bare) }, func(b *Book, v float64) { b.Bare = v == 0 }},
	{"max_health", 1, 1000, "of players", func(b *Book) float64 { return float64(b.World.MaxHealth) }, func(b *Book, v float64) { b.World.MaxHealth = whole(v) }},
	{"regen", -20, 100, "health per second for everybody; below 0 it hurts, down to 1", func(b *Book) float64 { return b.World.Regen }, func(b *Book, v float64) { b.World.Regen = v }},
	{damageKey, 0, 20, "times all damage to players", func(b *Book) float64 { return b.World.Damage }, func(b *Book, v float64) { b.World.Damage = v }},
	{"healing", 0, 1000, "of a medkit", func(b *Book) float64 { return float64(b.World.Healing) }, func(b *Book, v float64) { b.World.Healing = whole(v) }},
	{"respawn", 0.5, 10, "seconds until the dead come back", func(b *Book) float64 { return seconds(b.World.Respawn) }, func(b *Book, v float64) { b.World.Respawn = ticks(v) }},
	{"protection", 0, 10, "seconds in which nobody can hurt who just came back", func(b *Book) float64 { return seconds(b.World.Protection) }, func(b *Book, v float64) { b.World.Protection = ticks(v) }},
	{"crates", 0, 30, "how many stand around", func(b *Book) float64 { return float64(b.World.Crates) }, func(b *Book, v float64) { b.World.Crates = whole(v) }},
	{"languages", 0, 6, "how many programming language animals live here at once", func(b *Book) float64 { return float64(b.World.Languages) }, func(b *Book, v float64) { b.World.Languages = whole(v) }},
	{"mischief", 0, 1, "0 stops the events that hit everybody now and then", func(b *Book) float64 { return flag(b.World.Mischief) }, func(b *Book, v float64) { b.World.Mischief = v != 0 }},
	{"dark", 0, 1, "1 is night: everybody sees only what is near", func(b *Book) float64 { return flag(b.World.Dark) }, func(b *Book, v float64) { b.World.Dark = v != 0 }},
	{"hiding", 0, 1, "0 lets no bush or crate hide anybody", func(b *Book) float64 { return flag(b.World.Hiding) }, func(b *Book, v float64) { b.World.Hiding = v != 0 }},
	{"looting", 0, 1, "0 lets the dead keep what they had instead of leaving a grave", func(b *Book) float64 { return flag(b.World.Looting) }, func(b *Book, v float64) { b.World.Looting = v != 0 }},
	{"bot_skill", 0, 1, "of the bots that fill up the match: 0 hits nothing, 1 is a nightmare", func(b *Book) float64 { return b.World.BotSkill }, func(b *Book, v float64) { b.World.BotSkill = v }},
	{"bot_nerve", 0, 1, "0 and bots run away from everybody, 1 and they never do", func(b *Book) float64 { return b.World.BotNerve }, func(b *Book, v float64) { b.World.BotNerve = v }},
}

var gunKnobs = []knob[gun]{
	{damageKey, 0, 1000, "of each bullet; players have 100 health", func(g *gun) float64 { return float64(g.Damage) }, func(g *gun, v float64) { g.Damage = whole(v) }},
	{"pellets", 1, rules.MaxPellets, "bullets per shot", func(g *gun) float64 { return float64(g.Pellets) }, func(g *gun, v float64) { g.Pellets = whole(v) }},
	{"cooldown", 0.03, 4, "seconds between shots", func(g *gun) float64 { return seconds(g.Cooldown) }, func(g *gun, v float64) { g.Cooldown = atLeastOneTick(v) }},
	{"magazine", 1, 255, "rounds in it. 255 is for what is no gun, such as a sword or a fist: it never runs out, and nobody sees a number", func(g *gun) float64 { return float64(g.Magazine) }, func(g *gun, v float64) { g.Magazine = whole(v) }},
	{"reload", 0.02, 4, "seconds", func(g *gun) float64 { return seconds(g.Reload) }, func(g *gun, v float64) { g.Reload = atLeastOneTick(v) }},
	{"scatter", 0, 180, "degrees to each side", func(g *gun) float64 { return degrees(g.Scatter) }, func(g *gun, v float64) { g.Scatter = radians(v) }},
	{"speed", 60, 4000, "of its bullets, units per second", func(g *gun) float64 { return g.BulletSpeed }, func(g *gun, v float64) { g.BulletSpeed = v }},
	{"life", 0.05, 3, "seconds that a bullet flies: with speed, its range", func(g *gun) float64 { return seconds(g.Life) }, func(g *gun, v float64) { g.Life = min(rules.MaxLife, atLeastOneTick(v)) }},
	{"bounces", 0, 20, "off rocks", func(g *gun) float64 { return float64(g.Bounces) }, func(g *gun, v float64) { g.Bounces = whole(v) }},
	{"edges", 0, 1, "1 bounces off the edge of the map too", func(g *gun) float64 { return flag(g.Edges) }, func(g *gun, v float64) { g.Edges = v != 0 }},
	{"ghost", 0, 1, "1 flies through rocks", func(g *gun) float64 { return flag(g.Ghost) }, func(g *gun, v float64) { g.Ghost = v != 0 }},
	{"returns", 0, 1, "1 is a boomerang: the bullet flies out, about 0.4 * speed * life far, turns, and is back where it was shot when its life is over. Give it a life of 1.2 or more. It cannot hurt who threw it", func(g *gun) float64 { return flag(g.Returns) }, func(g *gun, v float64) { g.Returns = v != 0 }},
	{"curve", -720, 720, "degrees per second that bullets turn", func(g *gun) float64 { return degrees(g.Curve * second) }, func(g *gun, v float64) { g.Curve = radians(v) / second }},
	{"turn", -180, 180, "degrees between aim and shot: 180 shoots backwards", func(g *gun) float64 { return degrees(g.Turn) }, func(g *gun, v float64) { g.Turn = radians(v) }},
	{"size", 0, 80, "radius of a bullet on top of a point", func(g *gun) float64 { return g.Size }, func(g *gun, v float64) { g.Size = v }},
	{"blast", 0, 600, "radius of an explosion at the end of each bullet", func(g *gun) float64 { return g.Blast }, func(g *gun, v float64) { g.Blast = v }},
	{"recoil", -2000, 2000, "pushes the shooter back, units per second; below 0 forward", func(g *gun) float64 { return g.Recoil }, func(g *gun, v float64) { g.Recoil = v }},
	{"knock", -2000, 2000, "pushes whoever is hit away; below 0 pulls", func(g *gun) float64 { return g.Knock }, func(g *gun, v float64) { g.Knock = v }},
	{"pace", 0.1, 3, "how fast its owner walks, 1 is normal", func(g *gun) float64 { return g.Pace }, func(g *gun, v float64) { g.Pace = v }},
	{"paints", 0, 1, "1 covers whoever is hit in paint, also their screen", func(g *gun) float64 { return flag(g.Paints) }, func(g *gun, v float64) { g.Paints = v != 0 }},
	{"endless", 0, 1, "1 never runs out of spare ammo", func(g *gun) float64 { return flag(g.Endless) }, func(g *gun, v float64) { g.Endless = v != 0 }},
}

var creatureKnobs = []knob[Creature]{
	{"size", 16, 400, "across; a player is 80", func(c *Creature) float64 { return 2 * c.Radius }, func(c *Creature, v float64) { c.Radius = v / 2 }},
	{"health", 1, 20000, "", func(c *Creature) float64 { return float64(c.Health) }, func(c *Creature, v float64) { c.Health = whole(v) }},
	{"speed", 0, 1200, "units per second", func(c *Creature) float64 { return c.Speed }, func(c *Creature, v float64) { c.Speed = v }},
	{"sight", 0, 5000, "how far it notices players", func(c *Creature) float64 { return c.Sight }, func(c *Creature, v float64) { c.Sight = v }},
	{damageKey, -1000, 1000, "of a bite; below 0 it heals whom it touches", func(c *Creature) float64 { return float64(c.Damage) }, func(c *Creature, v float64) { c.Damage = whole(v) }},
	{"every", 0.1, 10, "seconds between two bites or shots", func(c *Creature) float64 { return seconds(c.Every) }, func(c *Creature, v float64) { c.Every = atLeastOneTick(v) }},
	{"lifetime", 0, 600, "seconds until it leaves, 0 for never", func(c *Creature) float64 { return seconds(c.Lifetime) }, func(c *Creature, v float64) { c.Lifetime = ticks(v) }},
	{"count", 0, 40, "how many the world always has", func(c *Creature) float64 { return float64(c.Count) }, func(c *Creature, v float64) { c.Count = whole(v) }},
	{"turns", 0, 1, "1 for a picture from above that turns to where it goes", func(c *Creature) float64 { return flag(c.Turns) }, func(c *Creature, v float64) { c.Turns = v != 0 }},
}

var screenKnobs = []knob[Screen]{
	{"turn", -180, 180, "degrees that the whole picture is turned", func(s *Screen) float64 { return degrees(s.Turn) }, func(s *Screen, v float64) { s.Turn = radians(v) }},
	{"flip", 0, 1, "1 swaps left and right", func(s *Screen) float64 { return flag(s.Flip) }, func(s *Screen, v float64) { s.Flip = v != 0 }},
	{"zoom", 1, 3, "", func(s *Screen) float64 { return s.Zoom }, func(s *Screen, v float64) { s.Zoom = v }},
	{"wobble", 0, 1, "drunk", func(s *Screen) float64 { return s.Wobble }, func(s *Screen, v float64) { s.Wobble = v }},
}

// lookNames are the things that can look like something else.
var lookNames = map[string]string{
	"player": "everybody else", "self": "one's own character", "rock": "", "bush": "", "crate": "", "grave": "",
	"medkit": "", "ammo": "", "box": "", "cookie": "", "ground": "a color such as #d8c27a",
}

func find[T any](knobs []knob[T], name string) *knob[T] {
	for i := range knobs {
		if knobs[i].name == name {
			return &knobs[i]
		}
	}
	return nil
}

func names[T any](knobs []knob[T]) []string {
	all := make([]string, len(knobs))
	for i, k := range knobs {
		all[i] = k.name
	}
	return all
}

func describe[T any](to *strings.Builder, knobs []knob[T], normal *T) {
	for _, k := range knobs {
		now := ""
		if normal != nil {
			now = fmt.Sprintf("now %.4g, ", k.get(normal))
		}
		fmt.Fprintf(to, "  %s: %s%.4g..%.4g. %s\n", k.name, now, k.min, k.max, k.doc)
	}
}
