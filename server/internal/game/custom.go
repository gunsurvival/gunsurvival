package game

import (
	"math"
	"slices"

	"github.com/mlange-42/ark/ecs"

	"github.com/gunsurvival/gunsurvival/server/internal/law"
	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

// Custom is what laws did to one player or creature. A law that goes takes it back.
type Custom struct {
	Look  string // "" for its own
	Label string // over its head
	Tint  string // a color, or ""
	// Beacon is what the arrow says that leads everybody there, "" for none.
	Beacon string
	Team   int // 0 for none
	Pace   int // in percent
	Size   int // in percent

	law uint32 // the last one that changed something
}

func newCustom() *Custom { return &Custom{Pace: 100, Size: 100} }

// Zone is a circle on the ground.
type Zone struct {
	Radius float64
	Color  string
	Label  string
	Beacon string // as in Custom

	law    uint32
	follow ecs.Entity
}

func (w *World) newZone(ref *ref, at rules.Place, z Zone, ticks int) {
	w.later(func() {
		e := ecs.NewMap4[Thing, rules.Place, Zone, Lifetime](w.ecs).NewEntity(&Thing{ref.id}, &at, &z, &Lifetime{ticks})
		ref.born(e)
	})
}

// javaPace is what coffee does, in percent.
const javaPace = 122

// refresh makes a player or a creature as fast and as large as it is supposed to be.
func (w *World) refresh(e ecs.Entity) {
	c := w.custom.Get(e)
	if hands := w.hands.Get(e); hands != nil {
		hands.Pace, hands.Size = c.Pace, c.Size
		if w.player.Get(e).runtime == Java {
			hands.Pace = c.Pace * javaPace / 100
		}
		w.body.Get(e).Radius = hands.Radius()
		return
	}
	if b := w.beast.Get(e); b != nil {
		w.body.Get(e).Radius = w.stats(b.Kind).radius * float64(c.Size) / 100
	}
}

// push makes somebody slide off, by so many units per second at first. Creatures jump.
func (w *World) push(e ecs.Entity, x, y float64) {
	if hands := w.hands.Get(e); hands != nil {
		hands.Push(x, y)
		return
	}
	if w.standsStill(e) || w.beast.Get(e) == nil && w.crate.Get(e) == nil && w.item.Get(e) == nil {
		return
	}
	// As far as a player would slide in the end.
	const slides = 10.0 / rules.TickRate
	at := w.place.Get(e)
	to := rules.Place{X: at.X + clamp(x*slides, 300), Y: at.Y + clamp(y*slides, 300)}
	w.withoutCrate(e, func() { *at = w.Map.PushOut(to, w.body.Get(e).Radius) })
}

// withoutCrate runs f as if e was not in anybody's way, if it is a crate: least of all in its own.
func (w *World) withoutCrate(e ecs.Entity, f func()) {
	if w.crate.Get(e) == nil {
		f()
		return
	}
	at, all := *w.place.Get(e), w.Map.Crates
	w.Map.Crates = slices.DeleteFunc(slices.Clone(all), func(other rules.Place) bool { return other == at })
	f()
	w.Map.Crates = append(w.Map.Crates, *w.place.Get(e))
}

func clamp(v, most float64) float64 { return max(-most, min(v, most)) }

// give puts something into somebody's hands, by its name.
func (w *World) give(player ecs.Entity, name string) {
	item, ok := w.itemOf(name)
	if !ok {
		return
	}
	hands, p := w.hands.Get(player), w.player.Get(player)
	switch item.Kind {
	case AmmoItem:
		w.giveAmmo(hands)
	case MedkitItem:
		health := w.health.Get(player)
		health.Now = min(health.Max, health.Now+w.book.World.Healing)
	case GunItem:
		slot := hands.Slot
		for i := range hands.Slots {
			if hands.Slots[i].Gun == item.Held.Gun {
				slot = i
			}
		}
		if hands.Slots[slot].Gun != item.Held.Gun && hands.Slots[slot].Gun != rules.NoGun && hands.Slots[1-slot].Gun == rules.NoGun {
			slot = 1 - slot
		}
		hands.Slots[slot], hands.Slot, hands.Reloading, hands.Wait = item.Held, slot, false, 0
	case BoxItem:
		hands.Boxed = true
	case RuntimeItem:
		p.runtime, p.cooldown = item.Runtime, 0
		w.refresh(player)
	case SudoItem:
		w.becomeRoot(player)
	case CookieItem:
		w.eatCookie(player)
	case takenItem:
	default:
	}
}

// Words of the laws that mean several things.
const (
	ammoWord   = "ammo"
	pythonWord = "python"
	crateWord  = "crate"
	cookieWord = "cookie"
)

var (
	itemNames    = [...]string{AmmoItem: ammoWord, MedkitItem: "medkit", BoxItem: "box", SudoItem: "sudo", CookieItem: cookieWord, takenItem: ""}
	runtimeNames = [...]string{NoRuntime: "", Golang: "go", Java: "java", Node: "node", Python: pythonWord, Rust: "rust", PHP: "php"}
)

// itemOf finds what laws call by that name.
func (w *World) itemOf(name string) (Item, bool) {
	if name == "" {
		return Item{}, false
	}
	for kind, n := range itemNames {
		if n == name {
			return Item{Kind: ItemKind(kind)}, true
		}
	}
	for r, n := range runtimeNames {
		if n == name {
			return runtimeItem(Runtime(r)), true
		}
	}
	if gun := w.book.Guns[name]; gun != rules.NoGun {
		return w.gunItem(gun), true
	}
	return Item{}, false
}

func (w *World) nameOfItem(item Item) string {
	switch item.Kind {
	case GunItem:
		return w.gunName(item.Held.Gun)
	case RuntimeItem:
		return runtimeNames[item.Runtime]
	case AmmoItem, MedkitItem, BoxItem, SudoItem, CookieItem, takenItem:
		return itemNames[item.Kind]
	default:
		return ""
	}
}

var causeNames = [...]string{
	ByBullet: "bullet", ByRicochet: "ricochet", ByBlast: "blast", ByDaemon: "daemon", ByCrawler: "crawler", ByClown: "clown",
	ByCrab: "crab", ByPython: pythonWord, ByElephant: "elephant", BySky: "sky", ByPod: "pod", ByCreature: "creature", ByLaw: "law",
}

func (b Blame) cause() string {
	if b.Cause == ByCreature && b.What != "" {
		return b.What
	}
	return causeNames[b.Cause]
}

// creatureFell is for every creature, before its own reaction.
func (w *World) creatureFell(self ecs.Entity, by Blame) {
	b := w.beast.Get(self)
	if killer := w.seat(by.Player); killer != nil {
		w.earn(killer, pointsForCreature)
	}
	var loot []Item
	for _, name := range w.book.Creatures[b.Kind].Drops {
		if item, ok := w.itemOf(name); ok {
			loot = append(loot, item)
		}
	}
	w.dropLoot(*w.place.Get(self), loot)
	w.hook("on_creature_death", w.thingOf(self), w.playerThing(by.Player))
}

// creatureDied is the reaction of those that laws came up with.
func (w *World) creatureDied(self ecs.Entity, by Blame) { w.beastGone(self, by) }

const (
	chargeTicks = 40
	restTicks   = 70
	circleAt    = 190
	followAt    = 120
)

// mindful is the mind of every creature that a law gave one.
func (w *World) mindful(self ecs.Entity) {
	at, b := *w.place.Get(self), w.beast.Get(self)
	c := &w.book.Creatures[b.Kind]
	mind := b.mind
	if mind == "" {
		mind = c.Mind
	}
	b.wait = max(0, b.wait-1)
	prey := b.target
	var distance float64
	if w.alive(prey) {
		distance = at.Distance(*w.place.Get(prey.entity))
	} else {
		prey, distance = w.preyFor(b.owner, at, c.Sight)
	}
	leader := b.owner
	if !w.alive(leader) {
		leader = prey
	}
	if prey != nil && c.Damage != 0 && b.wait == 0 && mind != law.MindShoot && distance < w.body.Get(self).Radius+w.body.Get(prey.entity).Radius+reach {
		b.wait = max(1, c.Every)
		w.happen(Bite, *w.place.Get(prey.entity))
		w.hurt(prey.entity, c.Damage, w.blameOf(b))
	}
	if mind == law.MindStill || prey == nil && leader == nil && mind != "wander" {
		if mind != law.MindStill {
			w.wander(self)
		}
		return
	}
	switch mind {
	case "chase":
		if prey == nil {
			w.walk(self, *w.place.Get(leader.entity), 1)
		} else if distance > w.body.Get(self).Radius+w.body.Get(prey.entity).Radius {
			w.walk(self, *w.place.Get(prey.entity), 1)
		}
	case fleeWord:
		if prey == nil {
			w.wander(self)
		} else {
			w.walk(self, *w.place.Get(prey.entity), -1)
		}
	case "follow":
		w.follow(self, *w.place.Get(leader.entity))
	case "guard":
		home := *w.place.Get(leader.entity)
		if prey != nil && home.Distance(*w.place.Get(prey.entity)) < c.Sight {
			w.walk(self, *w.place.Get(prey.entity), 1)
		} else {
			w.follow(self, home)
		}
	case "circle":
		to := *w.place.Get(leader.entity)
		angle := math.Atan2(at.Y-to.Y, at.X-to.X) + 0.6
		w.walk(self, rules.Place{X: to.X + circleAt*math.Cos(angle), Y: to.Y + circleAt*math.Sin(angle)}, 1)
	case law.MindShoot:
		w.gunner(self, prey, distance)
	case "charge":
		w.charge(self, prey)
	default:
		w.wander(self)
	}
}

// follow runs after a leader, and hangs around them once it is there.
func (w *World) follow(self ecs.Entity, leader rules.Place) {
	at, b := *w.place.Get(self), w.beast.Get(self)
	if at.Distance(leader) > 2*followAt {
		w.walk(self, leader, 1)
		return
	}
	b.bored--
	if b.bored <= 0 || at.Distance(b.goal) < followAt/4 || b.goal.Distance(leader) > 1.5*followAt {
		b.bored = rules.TickRate + w.rng.IntN(rules.TickRate)
		sin, cos := math.Sincos(w.rng.Float64() * 2 * math.Pi)
		b.goal = w.Map.PushOut(rules.Place{X: leader.X + cos*followAt, Y: leader.Y + sin*followAt}, w.body.Get(self).Radius)
	}
	w.walk(self, b.goal, 0.6)
}

func (w *World) blameOf(b *Beast) Blame {
	by := Blame{Cause: ByCreature, What: w.book.Creatures[b.Kind].Called()}
	if b.owner != nil {
		by.Player = b.owner.ID
	}
	return by
}

func (w *World) gunner(self ecs.Entity, prey *Seat, distance float64) {
	if prey == nil {
		w.wander(self)
		return
	}
	at, b, target := *w.place.Get(self), w.beast.Get(self), *w.place.Get(prey.entity)
	switch {
	case distance > podFarthest:
		w.walk(self, target, 1)
	case distance < podNearest:
		w.walk(self, target, -1)
	default: // close enough
	}
	b.Aim = math.Atan2(target.Y-at.Y, target.X-at.X)
	if b.wait > 0 {
		return
	}
	c := &w.book.Creatures[b.Kind]
	b.wait = max(1, c.Every)
	gun := w.book.Guns[c.Gun]
	if gun == rules.NoGun {
		gun = rules.Revolver
	}
	by := w.blameOf(b)
	by.Gun = gun
	w.volley(self, at, b.Aim, by)
}

// volley is one shot of a gun that nobody holds.
func (w *World) volley(from ecs.Entity, at rules.Place, angle float64, by Blame) {
	stats := w.gun(by.Gun)
	for range stats.Pellets {
		if !w.allowed(nil, &w.spent.bullets, maxBullets, "bullets") {
			return
		}
		w.shoot(from, at, onWire(angle+stats.Turn+stats.Scatter*(2*w.rng.Float64()-1)), by.Gun, by)
	}
}

// onWire is the angle that clients will hear of.
func onWire(angle float64) float64 {
	const steps = 4096 / (2 * math.Pi)
	return math.Round(angle*steps) / steps
}

// charge takes aim, and runs straight on.
func (w *World) charge(self ecs.Entity, prey *Seat) {
	b := w.beast.Get(self)
	b.bored--
	switch {
	case b.bored > restTicks:
		w.walk(self, b.goal, 3)
	case b.bored > 0 && prey != nil:
		at, target := *w.place.Get(self), *w.place.Get(prey.entity)
		b.Aim = math.Atan2(target.Y-at.Y, target.X-at.X)
	case prey == nil:
		w.wander(self)
	default:
		at, target := *w.place.Get(self), *w.place.Get(prey.entity)
		sin, cos := math.Sincos(math.Atan2(target.Y-at.Y, target.X-at.X))
		b.goal = rules.Place{X: at.X + 4000*cos, Y: at.Y + 4000*sin}
		b.bored = restTicks + chargeTicks
	}
}
