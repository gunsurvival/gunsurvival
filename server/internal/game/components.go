package game

import (
	"github.com/mlange-42/ark/ecs"

	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

// An entity is nothing but a set of these components. Two of them come from package rules,
// because clients share them: rules.Place, and rules.Hands for players.
//
// The first group says what an entity is and has. The second says how it reacts, each
// kind in its own way: a new kind of thing is a file that puts such a set together.

// Thing is an entity that clients may see, by this ID.
type Thing struct{ ID uint32 }

// Body can be touched. With Health it can also be shot.
type Body struct{ Radius float64 }

type Health struct{ Now, Max int }

// Trail is where something was after recent ticks, by tick. Bullets hit it there.
type Trail [maxBehind + 1]rules.Place

func (t *Trail) remember(tick uint32, at rules.Place) { t[tick%uint32(len(t))] = at }

func (t *Trail) at(tick uint32) rules.Place { return t[tick%uint32(len(t))] }

// Lifetime removes an entity when it runs out, without a death.
type Lifetime struct{ Ticks int }

// OnShot runs when a bullet hits, before the damage is done.
type OnShot struct {
	React func(w *World, self ecs.Entity, by Blame)
}

// OnTouch runs in every tick in which a living player touches it.
type OnTouch struct {
	React func(w *World, self, player ecs.Entity)
}

// OnDeath runs once when the health is gone. It has to remove the entity, if it should go.
type OnDeath struct {
	React func(w *World, self ecs.Entity, by Blame)
}

// OnExpiry runs when the lifetime is over, before the entity goes.
type OnExpiry struct {
	React func(w *World, self ecs.Entity)
}

// Mind runs in every tick: it makes a creature.
type Mind struct {
	Think func(w *World, self ecs.Entity)
}

// Cause is what somebody died of.
type Cause int

const (
	ByBullet Cause = iota
	ByRicochet
	ByBlast
	ByDaemon
	ByCrawler
	ByClown
	ByCrab
	ByPython
	ByElephant
	BySky
	ByPod
	ByCreature // that a law came up with
	ByLaw
)

// Blame is who did it, and with what.
type Blame struct {
	Player PlayerID // 0 if no player did
	Cause  Cause
	Gun    rules.GunKind
	What   string // the creature or the law
}

// stores give access to one component of an entity: nil if it has none.
type stores struct {
	thing    *ecs.Map[Thing]
	place    *ecs.Map[rules.Place]
	hands    *ecs.Map[rules.Hands]
	body     *ecs.Map[Body]
	health   *ecs.Map[Health]
	trail    *ecs.Map[Trail]
	lifetime *ecs.Map[Lifetime]
	onShot   *ecs.Map[OnShot]
	onTouch  *ecs.Map[OnTouch]
	onDeath  *ecs.Map[OnDeath]
	onExpiry *ecs.Map[OnExpiry]
	mind     *ecs.Map[Mind]

	player    *ecs.Map[Player]
	bullet    *ecs.Map[Bullet]
	crate     *ecs.Map[Crate]
	grave     *ecs.Map[Grave]
	item      *ecs.Map[Item]
	beast     *ecs.Map[Beast]
	happening *ecs.Map[Happening]
	decoy     *ecs.Map[Decoy]
	sign      *ecs.Map[Sign]
	custom    *ecs.Map[Custom]
	zone      *ecs.Map[Zone]
}

func newStores(w *ecs.World) stores {
	return stores{
		thing: ecs.NewMap[Thing](w), place: ecs.NewMap[rules.Place](w), hands: ecs.NewMap[rules.Hands](w),
		body: ecs.NewMap[Body](w), health: ecs.NewMap[Health](w), trail: ecs.NewMap[Trail](w),
		lifetime: ecs.NewMap[Lifetime](w), onShot: ecs.NewMap[OnShot](w), onTouch: ecs.NewMap[OnTouch](w),
		onDeath: ecs.NewMap[OnDeath](w), mind: ecs.NewMap[Mind](w), onExpiry: ecs.NewMap[OnExpiry](w), decoy: ecs.NewMap[Decoy](w),
		player: ecs.NewMap[Player](w), bullet: ecs.NewMap[Bullet](w), crate: ecs.NewMap[Crate](w),
		grave: ecs.NewMap[Grave](w), item: ecs.NewMap[Item](w), beast: ecs.NewMap[Beast](w),
		happening: ecs.NewMap[Happening](w), sign: ecs.NewMap[Sign](w),
		custom: ecs.NewMap[Custom](w), zone: ecs.NewMap[Zone](w),
	}
}

// filters find the entities with a set of components.
type filters struct {
	bullets    *ecs.Filter1[Bullet]
	targets    *ecs.Filter3[rules.Place, Body, Health]
	touchables *ecs.Filter3[rules.Place, Body, OnTouch]
	trails     *ecs.Filter2[rules.Place, Trail]
	mortals    *ecs.Filter1[Lifetime]
	minds      *ecs.Filter1[Mind]
	crates     *ecs.Filter3[Thing, rules.Place, Crate]
	graves     *ecs.Filter3[Thing, rules.Place, Grave]
	items      *ecs.Filter3[Thing, rules.Place, Item]
	beasts     *ecs.Filter4[Thing, rules.Place, Beast, Health]
	happenings *ecs.Filter3[Thing, rules.Place, Happening]
	decoys     *ecs.Filter3[Thing, rules.Place, Decoy]
	signs      *ecs.Filter3[Thing, rules.Place, Sign]
	customs    *ecs.Filter1[Custom]
	zones      *ecs.Filter3[Thing, rules.Place, Zone]
}

func newFilters(w *ecs.World) filters {
	return filters{
		bullets: ecs.NewFilter1[Bullet](w), targets: ecs.NewFilter3[rules.Place, Body, Health](w),
		touchables: ecs.NewFilter3[rules.Place, Body, OnTouch](w), trails: ecs.NewFilter2[rules.Place, Trail](w),
		mortals: ecs.NewFilter1[Lifetime](w), minds: ecs.NewFilter1[Mind](w),
		crates: ecs.NewFilter3[Thing, rules.Place, Crate](w), graves: ecs.NewFilter3[Thing, rules.Place, Grave](w),
		items: ecs.NewFilter3[Thing, rules.Place, Item](w), beasts: ecs.NewFilter4[Thing, rules.Place, Beast, Health](w),
		happenings: ecs.NewFilter3[Thing, rules.Place, Happening](w), decoys: ecs.NewFilter3[Thing, rules.Place, Decoy](w),
		signs: ecs.NewFilter3[Thing, rules.Place, Sign](w), customs: ecs.NewFilter1[Custom](w),
		zones: ecs.NewFilter3[Thing, rules.Place, Zone](w),
	}
}
