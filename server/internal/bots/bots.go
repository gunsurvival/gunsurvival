// Package bots plays the game for those who are not there, so that a server is never empty.
// A bot sees what a player sees, and presses the same keys.
package bots

import (
	"cmp"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/gunsurvival/gunsurvival/server/internal/game"
	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

// Names say what bots are: the forest is somebody's production server, and these run on it.
var Names = []string{
	"cron", "systemd", "nginx", "zombie process", "backup_final_2", "log rotate", "healthcheck", "kswapd0",
	"flaky test", "left-pad", "legacy.jar", "unattended-upgr", "tmp cleaner", "/dev/null", "init", "port scanner",
}

const (
	shootsWithin = 620
	keepsAway    = 260
	arrived      = 40
	// Good enough to be a danger, bad enough to be a comfort.
	sloppy = 0.16
	// thinksEvery is in ticks. Nobody reacts faster.
	thinksEvery = 6
)

// Bot is the head of one player.
type Bot struct {
	rng    *rand.Rand
	phase  float64 // so that they do not all do the same at once
	tick   int
	in     game.Input
	goal   rules.Place
	bored  int // until it wants to go somewhere else
	last   rules.Place
	lost   bool // something is in the way
	target rules.Place
	aims   bool
}

// New is different for every seed.
func New(seed uint32) *Bot {
	rng := rand.New(rand.NewPCG(uint64(seed), 2)) //nolint:gosec // nothing secret comes from it
	return &Bot{rng: rng, phase: rng.Float64() * 100, tick: rng.IntN(thinksEvery)}
}

// Play is what it does in this tick.
//
// @param look looks at the world. It is only called when the bot thinks.
func (b *Bot) Play(look func() *game.View, m *rules.Map) game.Input {
	b.tick++
	b.in.Use, b.in.Taunt, b.in.Power, b.in.Swap = false, false, false, false
	if b.tick%thinksEvery != 0 {
		return b.in
	}
	v := look()
	if v.Self == nil || v.Self.Health == 0 {
		b.bored = 0
		return game.Input{}
	}
	b.fight(v)
	b.decide(v, m)
	me := v.Self.Place
	b.in.MoveX, b.in.MoveY = 0, 0
	if d := me.Distance(b.goal); d > arrived/2 {
		b.in.MoveX, b.in.MoveY = (b.goal.X-me.X)/d, (b.goal.Y-me.Y)/d
	}
	return b.in
}

// fight aims at whoever is near, or at least at a crate.
func (b *Bot) fight(v *game.View) {
	me := v.Self.Place
	var enemies []rules.Place
	crates := make([]rules.Place, 0, len(v.Crates))
	for i := range v.Players {
		if p := &v.Players[i]; !p.Protected && (v.Self.Team == 0 || p.Team != v.Self.Team) {
			enemies = append(enemies, p.Place)
		}
	}
	for i := range v.Beasts {
		enemies = append(enemies, v.Beasts[i].Place)
	}
	for i := range v.Crates {
		crates = append(crates, v.Crates[i].Place)
	}
	seconds := float64(b.tick) / rules.TickRate
	enemy, fights := nearest(me, enemies)
	b.target, b.aims = enemy, fights
	if !fights {
		if crate, found := nearest(me, crates); found {
			b.in.Aim, fights = angle(me, crate), true
		}
	} else {
		b.in.Aim = angle(me, enemy) + sloppy*math.Sin(2.7*seconds+b.phase)
	}
	b.in.Shoot = fights && math.Sin(1.1*seconds+b.phase) > -0.5
}

// decide where to go: loot first, not too close to anybody, and else about, often from bush to bush.
func (b *Bot) decide(v *game.View, m *rules.Map) {
	me := v.Self.Place
	b.bored -= thinksEvery
	stuck := b.in.MoveX != 0 && me.Distance(b.last) < 1
	b.last = me
	if stuck {
		sin, cos := math.Sincos(b.rng.Float64() * 2 * math.Pi)
		b.goal, b.bored, b.lost = rules.Place{X: me.X + 400*cos, Y: me.Y + 400*sin}, rules.TickRate/2, true
		return
	}
	if b.lost && b.bored > 0 {
		return
	}
	b.lost = false
	var loot []rules.Place
	for i := range v.Items {
		if v.Items[i].Kind != game.BoxItem {
			loot = append(loot, v.Items[i].Place)
		}
	}
	if at, found := nearest(me, loot); found && me.Distance(at) > arrived/2 {
		b.goal = at
		return
	}
	if b.aims && me.Distance(b.target) < keepsAway {
		b.goal = rules.Place{X: 2*me.X - b.target.X, Y: 2*me.Y - b.target.Y}
		return
	}
	if b.bored > 0 && me.Distance(b.goal) > arrived {
		return
	}
	b.bored = 150 + b.rng.IntN(240)
	b.goal = rules.Place{X: b.rng.Float64() * m.Size, Y: b.rng.Float64() * m.Size}
	if len(m.Bushes) > 0 && b.rng.Float64() < 0.4 {
		b.goal = m.Bushes[b.rng.IntN(len(m.Bushes))].Place
	}
	b.in.Taunt = b.rng.Float64() < 0.1
	b.in.Use = b.rng.Float64() < 0.3
	b.in.Power = b.rng.Float64() < 0.7
	b.in.Swap = v.Self.Slots[1-v.Self.Slot].Gun != rules.NoGun && b.rng.Float64() < 0.5
}

func nearest(me rules.Place, all []rules.Place) (at rules.Place, found bool) {
	if len(all) == 0 {
		return at, false
	}
	at = slices.MinFunc(all, func(a, b rules.Place) int { return cmp.Compare(me.Distance(a), me.Distance(b)) })
	return at, me.Distance(at) < shootsWithin
}

func angle(from, to rules.Place) float64 { return math.Atan2(to.Y-from.Y, to.X-from.X) }
