package game

import (
	"math"

	"github.com/mlange-42/ark/ecs"
	"go.starlark.net/starlark"

	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

const (
	respawnTicks = 3 * rules.TickRate
	protectTicks = 2 * rules.TickRate
	medkitHeals  = 45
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
	tracked  int // by a cookie, ticks left

	// What laws did to them, in ticks.
	safe, invisible, frozen int
}

func (w *World) newPlayer(s *Seat) ecs.Entity {
	make1 := ecs.NewMap5[Thing, rules.Place, rules.Hands, Body, Health](w.ecs)
	make2 := ecs.NewMap4[Trail, Player, OnDeath, Custom](w.ecs)
	e := make1.NewEntity(w.newThing(), &rules.Place{}, &rules.Hands{}, &Body{rules.PlayerRadius}, &Health{Max: w.book.World.MaxHealth})
	make2.Add(e, &Trail{}, &Player{seat: s}, &OnDeath{(*World).playerDied}, newCustom())
	w.spawn(e)
	return e
}

func (w *World) spawn(e ecs.Entity) {
	w.moveTo(e, w.safePlace(rules.PlayerRadius))
	p, hands := w.player.Get(e), w.newHands()
	fresh := Player{seat: p.seat, timer: w.book.World.Protection}
	if !w.book.World.Looting && p.seat.kept != nil {
		hands.Slots, hands.Slot, fresh.runtime = p.seat.kept.slots, p.seat.kept.slot, p.seat.kept.runtime
		w.checkHands(&hands, w.book.World.Gun) // the law of a gun may be gone
	}
	p.seat.kept = nil
	hands.Protected = fresh.timer > 0
	*p, *w.hands.Get(e) = fresh, hands
	w.health.Get(e).Now = w.health.Get(e).Max
	for _, name := range w.book.World.Start {
		w.give(e, name)
	}
	w.refresh(e)
	w.later(func() { w.hook("on_spawn", w.thingOf(e)) })
}

// Apply plays what the player did in one tick. A player moves only through inputs,
// never between them, so a client that replays its inputs gets the same result.
// Inputs come from untrusted clients: non-finite numbers are ignored and the movement
// vector is capped at length 1. The player saw the world as it was behind ticks ago.
func (w *World) Apply(id PlayerID, in Input, behind int) {
	s := w.seat(id)
	if w.halted > 0 || !w.alive(s) || !finite(in.MoveX) || !finite(in.MoveY) || !finite(in.Aim) {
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
	if w.stop.left > 0 && !w.stop.moves(s) {
		in = Input{Aim: hands.Aim} // not even looking around
	}
	before := *at
	fired := rules.Step(at, hands, in.Input, &ground, &w.book.Tuning)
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
		w.hook("on_taunt", w.thingOf(s.entity))
	}
	if in.Power && !hands.Boxed && !hands.Frozen {
		w.usePower(s)
		w.hook("on_power", w.thingOf(s.entity))
		w.flush()
	}
	if fired > 0 {
		drawn := w.stop.left == 0 && !w.stop.seen(w.tick-uint32(min(max(behind, 0), int(w.tick)))) //nolint:gosec // small
		p.noise = shotNoise
		gun := hands.Held().Gun
		if w.hook("on_shoot", w.thingOf(s.entity), starlark.String(w.gunName(gun))) == starlark.False {
			fired = 0
			if !w.heldBack[gun] {
				w.heldBack[gun], w.rulesChanged = true, true
			}
		}
		for i := range fired {
			w.newBullet(s.entity, *at, hands.PelletAngle(i, &w.book.Tuning), gun, Blame{Player: id, Gun: gun}, behind, drawn && !w.heldBack[gun])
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
		p.tracked = max(0, p.tracked-1)
		p.safe = max(0, p.safe-1)
		p.invisible = max(0, p.invisible-1)
		if p.frozen > 0 {
			p.frozen--
			if p.frozen == 0 {
				w.freeze()
			}
		}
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
	p.timer = w.book.World.Respawn
	news := News{Victim: victim.ID, By: by, Dethroned: w.leader == victim.ID}
	w.rosterChanged = true
	victim.Streak = 0
	victim.watching = by.Player
	if killer := w.seat(by.Player); killer != nil && killer != victim {
		killer.Kills++
		news.Points = w.rob(killer, victim)
		killer.Streak++
	}
	w.news = append(w.news, news)
	w.crown()
	w.happen(Death, at)
	if hands := w.hands.Get(self); w.book.World.Looting {
		w.bury(victim.ID, at, w.lootOf(self))
	} else {
		victim.kept = &kept{hands.Slots, hands.Slot, p.runtime}
	}
	var by1 starlark.Value = starlark.None
	if killer := w.seat(by.Player); killer != nil && killer.entity != (ecs.Entity{}) {
		by1 = w.thingOf(killer.entity)
	}
	w.hook("on_death", w.thingOf(self), by1, starlark.String(by.cause()))
}

// hidden players are in a bush and gave nobody a reason to look.
func (w *World) hidden(s *Seat) bool {
	p := w.player.Get(s.entity)
	if p.invisible > 0 {
		return true
	}
	if !w.book.World.Hiding {
		return false
	}
	still := p.still >= stillTicks || p.runtime == Python
	return still && p.root == 0 && p.tracked == 0 && p.noise == 0 && p.painted == 0 && w.Map.InBush(*w.place.Get(s.entity))
}

// disguised players look like a crate to everyone, until they move.
func (w *World) disguised(s *Seat) bool {
	if !w.alive(s) || !w.hands.Get(s.entity).Boxed || !w.book.World.Hiding {
		return false
	}
	p := w.player.Get(s.entity)
	return p.still >= stillTicks && p.root == 0 && p.tracked == 0
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
