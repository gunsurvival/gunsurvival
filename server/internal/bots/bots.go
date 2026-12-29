// Package bots plays the game for those who are not there, so that a server is never empty.
// A bot sees what a player sees, and presses the same keys. It also has the weaknesses of one: it needs a moment
// to notice somebody, its aim swings past the target, it forgets, and it takes things personally.
package bots

import (
	"math"
	"math/rand/v2"

	"github.com/gunsurvival/gunsurvival/server/internal/game"
	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

// Names say what bots are: the forest is somebody's production server, and these run on it.
var Names = []string{
	"cron", "systemd", "nginx", "zombie process", "backup_final_2", "log rotate", "healthcheck", "kswapd0",
	"flaky test", "left-pad", "legacy.jar", "unattended-upgr", "tmp cleaner", "/dev/null", "init", "port scanner",
}

const (
	arrived = 40
	// thinksEvery is in ticks. Hands move in between, but the plan stays.
	thinksEvery = 6
	// ignores what it could not pick up for so many ticks.
	ignores = 15 * rules.TickRate
	// shortRange is what only a sword or a claw has.
	shortRange = 260
)

// character is what makes one bot different from the next. All are 0..1.
type character struct {
	skill, nerve float64
	sneaky       float64 // likes bushes and crates
	greedy       float64 // for loot
	cheeky       float64 // celebrates
}

// Bot is the head of one player.
type Bot struct {
	rng   *rand.Rand
	who   character
	now   character // with what the laws want
	tick  int
	in    game.Input
	view  *game.View
	order *game.Order
	gun   *rules.GunStats
	reach float64 // of its gun, 0 without one

	known  []sight
	target int // of known, -1 for nobody
	moods  map[game.PlayerID]mood

	hand hand
	feet feet

	health    int
	hurt      int // when it was, in ticks
	typing    int // until when
	party     int // until when it celebrates
	grave     rules.Place
	heard     uint32 // the newest sound
	pressed   uint32 // the last key that a law wanted
	swapped   int
	useless   map[uint32]int // what it could not take, and until when it leaves that alone
	lastFight int
}

// New is different for every seed.
func New(seed uint32) *Bot {
	rng := rand.New(rand.NewPCG(uint64(seed), 2)) //nolint:gosec // nothing secret comes from it
	middling := func() float64 { return (rng.Float64() + rng.Float64()) / 2 }
	return &Bot{
		rng: rng, tick: rng.IntN(thinksEvery), target: -1, moods: map[game.PlayerID]mood{}, useless: map[uint32]int{},
		who:  character{skill: middling(), nerve: middling(), sneaky: rng.Float64(), greedy: rng.Float64(), cheeky: rng.Float64()},
		hurt: -1 << 20, lastFight: -1 << 20,
	}
}

// Play is what it does in this tick.
//
// @param look looks at the world. It is only called when the bot thinks.
func (b *Bot) Play(look func() *game.View, m *rules.Map, tuning *rules.Tuning) game.Input {
	b.tick++
	b.in.Use, b.in.Taunt, b.in.Power, b.in.Swap, b.in.Reload = false, false, false, false, false
	if b.tick%thinksEvery == 0 {
		b.view = look()
		if b.view.Self == nil || b.view.Self.Health == 0 {
			b.rest()
			return b.in
		}
		b.think(m, tuning)
	}
	if b.gun == nil {
		return b.in
	}
	b.moveHand()
	return b.in
}

// rest is for the dead. They keep their moods.
func (b *Bot) rest() {
	b.in, b.gun, b.known, b.target, b.feet, b.party, b.health = game.Input{}, nil, nil, -1, feet{}, 0, 0
}

func (b *Bot) think(m *rules.Map, tuning *rules.Tuning) {
	self := b.view.Self
	b.order = b.view.Order
	if b.order == nil {
		b.order = &game.Order{Skill: 0.5, Nerve: 0.5, Near: -1}
	}
	b.now = b.who
	b.now.skill, b.now.nerve = shifted(b.who.skill, b.order.Skill), shifted(b.who.nerve, b.order.Nerve)
	b.gun = tuning.Gun(self.Held().Gun)
	b.reach = gunReach(b.gun)
	b.notice()
	b.choose(m)
	b.aimHand(m)
	b.walk(m, tuning)
	b.press(m, tuning)
}

// shifted leaves everybody different as long as a law only leans to one side.
func shifted(own, wanted float64) float64 {
	return max(0, min(own+2*(wanted-0.5), 1))
}

func gunReach(gun *rules.GunStats) float64 {
	reach := gun.BulletSpeed * float64(gun.Life) / rules.TickRate
	if gun.Returns {
		reach *= 0.4
	}
	return reach
}

// closeUp is whether its weapon only hurts from near: a sword, a claw.
func (b *Bot) closeUp() bool { return b.reach > 0 && b.reach < shortRange }

func (b *Bot) maybe(chance float64) bool { return b.rng.Float64() < chance }

func (b *Bot) between(low, high int) int { return low + b.rng.IntN(high-low+1) }

func (b *Bot) wellness() float64 {
	return float64(b.view.Self.Health) / float64(max(1, b.view.Self.MaxHealth))
}

// press is about all keys that neither move nor shoot.
func (b *Bot) press(m *rules.Map, tuning *rules.Tuning) {
	self := b.view.Self
	if b.order.Press != "" && b.order.Number != b.pressed {
		b.pressed = b.order.Number
		b.in.Power = b.order.Press == "power"
		b.in.Taunt = b.order.Press == "taunt"
		b.in.Use = b.order.Press == "use"
		b.in.Reload = b.order.Press == "reload"
		return
	}
	fights := b.target >= 0
	held, other := self.Held(), self.Slots[1-self.Slot]
	counted := b.gun.Magazine < rules.Uncounted
	const settled = 40
	switch {
	case b.tick < b.swapped:
	case fights && b.betterGun(tuning, held, &other, self.Distance(b.known[b.target].Place)):
		b.in.Swap = true
		b.swapped = b.tick + b.between(60, 140)
	case !fights && counted && !self.Reloading && b.tick > b.lastFight+settled && held.Loaded < b.gun.Magazine*3/4 && (b.gun.Endless || held.Spare > 0):
		b.in.Reload = true
	default:
	}
	b.in.Use = b.wants(m)
	near := fights && self.Distance(b.known[b.target].Place) < 500
	if self.Runtime != game.NoRuntime && self.Cooldown == 0 && b.maybe(chanceIf(near, 0.12, 0.01)) {
		b.in.Power = true
	}
	if b.tick < b.party && b.maybe(0.15) {
		b.in.Taunt = true
	}
}

func chanceIf(yes bool, then, otherwise float64) float64 {
	if yes {
		return then
	}
	return otherwise
}

// betterGun is whether the one on the back is the one for now.
func (b *Bot) betterGun(tuning *rules.Tuning, held, other *rules.Held, distance float64) bool {
	worth := func(h *rules.Held) float64 {
		g := tuning.Gun(h.Gun)
		if h.Gun == rules.NoGun || h.Loaded == 0 && h.Spare == 0 && !g.Endless {
			return 0
		}
		perSecond := float64(g.Damage*g.Pellets) / float64(max(6, g.Cooldown))
		if h.Loaded == 0 {
			perSecond *= 0.4 // it takes a while
		}
		if distance > 0.9*gunReach(g) {
			perSecond *= 0.1
		}
		if g.Blast > distance {
			perSecond *= 0.1 // it would be the end of both
		}
		return perSecond
	}
	const clearly = 1.4
	return worth(other) > clearly*worth(held) && b.maybe(0.2+0.5*b.now.skill)
}

// wants is whether to press E for what lies here.
func (b *Bot) wants(m *rules.Map) bool {
	self := b.view.Self
	for i := range b.view.Items {
		item := &b.view.Items[i]
		if self.Distance(item.Place) > rules.PlayerRadius+game.ItemRadius {
			continue
		}
		switch item.Kind {
		case game.SudoItem:
			return true
		case game.BoxItem:
			return b.target < 0 && !m.InBush(self.Place) && b.maybe(0.05*b.now.sneaky)
		case game.GunItem, game.RuntimeItem:
			return b.maybe(0.04)
		case game.AmmoItem, game.MedkitItem, game.CookieItem: // nobody has to ask for these
		default:
		}
	}
	return false
}

func angle(from, to rules.Place) float64 { return math.Atan2(to.Y-from.Y, to.X-from.X) }

// turnTo is the shorter way from one angle to another.
func turnTo(from, to float64) float64 { return math.Remainder(to-from, 2*math.Pi) }

func ahead(from rules.Place, angle, distance float64) rules.Place {
	sin, cos := math.Sincos(angle)
	return rules.Place{X: from.X + cos*distance, Y: from.Y + sin*distance}
}
