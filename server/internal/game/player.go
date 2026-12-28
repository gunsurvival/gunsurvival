package game

import (
	"math"

	"github.com/mlange-42/ark/ecs"

	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

const (
	respawnTicks = 3 * rules.TickRate
	protectTicks = 2 * rules.TickRate
	paintedTicks = 9 * rules.TickRate
	tauntTicks   = rules.TickRate

	// maxBehind limits lag compensation to 150 ms. With a worse connection you have to aim
	// ahead for the rest, so that others are not hit long after they reached cover.
	maxBehind = 150 * rules.TickRate / 1000

	// Whoever stands still this long is hidden in a bush, or takes for a crate in one.
	stillTicks = 15
	// Whoever makes a noise is not hidden for this long.
	shotNoise = 70
	hurtNoise = 40
	// This close a hidden player is seen.
	sniffDistance = 130
	rustleEvery   = 22
)

// Input is what a player did during one tick.
type Input struct {
	rules.Input

	Use   bool // pick up or put on what lies here
	Taunt bool
	Power bool // of the runtime
}

// Player is what makes an entity somebody's own, besides their hands.
type Player struct {
	seat *Seat
	// timer counts down to coming back while dead, and to losing the protection after that.
	timer int
	// still counts the ticks without a step.
	still   int
	noise   int
	painted int
	taunted int
	using   bool

	runtime  Runtime
	cooldown int // until its power works again
	bugged   int // a bug sets it as long as it is there
	root     int // ticks left of it
}

func (w *World) newPlayer(s *Seat) ecs.Entity {
	make1 := ecs.NewMap5[Thing, rules.Place, rules.Hands, Body, Health](w.ecs)
	make2 := ecs.NewMap3[Trail, Player, OnDeath](w.ecs)
	e := make1.NewEntity(w.newThing(), &rules.Place{}, &rules.Hands{}, &Body{rules.PlayerRadius}, &Health{Max: rules.MaxHealth})
	make2.Add(e, &Trail{}, &Player{seat: s}, &OnDeath{(*World).playerDied})
	w.spawn(e)
	return e
}

func (w *World) spawn(e ecs.Entity) {
	w.moveTo(e, w.freePlace(rules.PlayerRadius))
	hands := rules.NewHands()
	hands.Protected = true
	*w.hands.Get(e) = hands
	w.health.Get(e).Now = rules.MaxHealth
	p := w.player.Get(e)
	*p = Player{seat: p.seat, timer: protectTicks}
}

// Apply plays what the player did in one tick. A player moves only through inputs,
// never between them, so a client that replays its inputs gets the same result.
// Inputs come from untrusted clients: non-finite numbers are ignored and the movement
// vector is capped at length 1. The player saw the world as it was behind ticks ago.
func (w *World) Apply(id PlayerID, in Input, behind int) {
	s := w.seat(id)
	if !w.alive(s) || !finite(in.MoveX) || !finite(in.MoveY) || !finite(in.Aim) {
		return
	}
	at, hands, p := w.place.Get(s.entity), w.hands.Get(s.entity), w.player.Get(s.entity)
	ground := *w.Map
	if w.disguised(s) {
		ground.Crates = nil // they are one of these themselves
		for _, c := range w.Map.Crates {
			if c != *at {
				ground.Crates = append(ground.Crates, c)
			}
		}
	}
	before := *at
	fired := rules.Step(at, hands, in.Input, &ground)
	if *at == before {
		p.still++
	} else {
		p.still = 0
	}
	p.using = p.using || in.Use
	if in.Taunt && p.taunted == 0 {
		p.taunted = tauntTicks
		p.noise = shotNoise
		w.happen(Taunt, *at)
	}
	if in.Power && !hands.Boxed {
		w.usePower(s)
		w.flush()
	}
	if fired > 0 {
		p.noise = shotNoise
		gun := hands.Held().Gun
		for i := range fired {
			w.shoot(s.entity, *at, hands.PelletAngle(i), gun, Blame{Player: id, Gun: gun}, behind)
		}
		w.flush()
	}
}

func (w *World) stepPlayers() {
	for _, s := range w.seats {
		if s.entity == (ecs.Entity{}) {
			continue
		}
		p := w.player.Get(s.entity)
		p.noise = max(0, p.noise-1)
		p.painted = max(0, p.painted-1)
		p.taunted = max(0, p.taunted-1)
		p.cooldown = max(0, p.cooldown-1)
		p.bugged = max(0, p.bugged-1)
		p.root = max(0, p.root-1)
		if w.alive(s) && p.still == 0 && p.runtime != Python && w.tick%rustleEvery == 0 {
			if at := *w.place.Get(s.entity); w.Map.InBush(at) {
				w.happen(Rustle, at)
			}
		}
		if p.timer == 0 {
			continue
		}
		p.timer--
		switch {
		case p.timer > 0:
		case !w.alive(s):
			w.spawn(s.entity)
		default:
			w.hands.Get(s.entity).Protected = false
		}
	}
}

func (w *World) playerDied(self ecs.Entity, by Blame) {
	p, at := w.player.Get(self), *w.place.Get(self)
	victim := p.seat
	p.timer = respawnTicks
	w.news = append(w.news, News{Victim: victim.ID, By: by, Dethroned: w.leader == victim.ID})
	w.rosterChanged = true
	victim.Streak = 0
	victim.watching = by.Player
	if killer := w.seat(by.Player); killer != nil && killer != victim {
		killer.Kills++
		killer.Streak++
	}
	w.crown()
	w.happen(Death, at)
	w.bury(victim.ID, at, w.lootOf(self))
}

// hidden players are in a bush and gave nobody a reason to look.
func (w *World) hidden(s *Seat) bool {
	p := w.player.Get(s.entity)
	still := p.still >= stillTicks || p.runtime == Python
	return still && p.root == 0 && p.noise == 0 && p.painted == 0 && w.Map.InBush(*w.place.Get(s.entity))
}

// disguised players look like a crate to everyone, until they move.
func (w *World) disguised(s *Seat) bool {
	if !w.alive(s) || !w.hands.Get(s.entity).Boxed {
		return false
	}
	p := w.player.Get(s.entity)
	return p.still >= stillTicks && p.root == 0
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
