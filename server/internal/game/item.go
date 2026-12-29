package game

import (
	"math"

	"github.com/mlange-42/ark/ecs"
	"go.starlark.net/starlark"

	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

// ItemKind is what lies on the ground.
type ItemKind int

const (
	AmmoItem ItemKind = iota
	MedkitItem
	GunItem
	BoxItem // an empty crate, to wear
	RuntimeItem
	SudoItem // see root.go
	// CookieItem heals completely, and then everybody knows where one is.
	CookieItem
	takenItem // about to go: nobody else gets it in this tick
)

const (
	// ItemRadius is known to clients, which say what a key would pick up.
	ItemRadius   = 26
	itemLifetime = 45 * rules.TickRate
	// Several items from one place land this far around it.
	spill = 48
)

type Item struct {
	Kind ItemKind
	Held rules.Held // of a GunItem

	Runtime Runtime // of a RuntimeItem
}

// gunItem is a gun with a full magazine and two spare ones.
func (w *World) gunItem(gun rules.GunKind) Item {
	magazine := w.gun(gun).Magazine
	return Item{Kind: GunItem, Held: rules.Held{Gun: gun, Loaded: magazine, Spare: min(2*magazine, 255)}}
}

func (w *World) dropItem(at rules.Place, item Item) {
	w.later(func() {
		gone := item.Kind == GunItem && w.gun(item.Held.Gun).Pellets == 0 // with the law it came from
		if gone || item.Kind == AmmoItem && w.freshenAmmo(at) {
			return
		}
		ecs.NewMap6[Thing, rules.Place, Body, Item, OnTouch, Lifetime](w.ecs).NewEntity(
			w.newThing(), &at, &Body{ItemRadius}, &item, &OnTouch{(*World).itemTouched}, &Lifetime{itemLifetime})
	})
}

// freshenAmmo lets a box that lies here already stay longer: one is enough, or a battlefield
// is all boxes.
func (w *World) freshenAmmo(at rules.Place) bool {
	const near = 160
	for q := w.items.Query(); q.Next(); {
		if _, other, item := q.Get(); item.Kind == AmmoItem && at.Distance(*other) < near {
			w.lifetime.Get(q.Entity()).Ticks = itemLifetime
			q.Close()
			return true
		}
	}
	return false
}

// dropLoot spreads several items around a place.
func (w *World) dropLoot(at rules.Place, loot []Item) {
	turn := w.rng.Float64() * 2 * math.Pi
	for i, item := range loot {
		spot := at
		if len(loot) > 1 {
			sin, cos := math.Sincos(turn + 2*math.Pi*float64(i)/float64(len(loot)))
			spot = w.Map.PushOut(rules.Place{X: at.X + cos*spill, Y: at.Y + sin*spill}, ItemRadius)
		}
		w.dropItem(spot, item)
	}
}

func (w *World) itemTouched(self, player ecs.Entity) {
	at, item := *w.place.Get(self), *w.item.Get(self)
	hands := w.hands.Get(player)
	if hands.Boxed && item.Kind != MedkitItem {
		return
	}
	var taken bool
	switch item.Kind {
	case MedkitItem:
		health := w.health.Get(player)
		if taken = health.Now < health.Max; taken {
			health.Now = min(health.Max, health.Now+w.book.World.Healing)
		}
	case AmmoItem:
		taken = w.giveAmmo(hands)
	case GunItem:
		taken = w.takeGun(player, hands, item.Held, at)
	case BoxItem:
		if taken = w.uses(player); taken {
			hands.Boxed = true
		}
	case RuntimeItem:
		taken = w.install(player, item.Runtime, at)
	case SudoItem:
		if taken = w.uses(player); taken {
			w.becomeRoot(player)
		}
	case CookieItem:
		w.eatCookie(player)
		taken = true
	case takenItem:
		return
	default:
		panic("an item without an effect")
	}
	if taken {
		w.item.Get(self).Kind = takenItem
		w.happen(Pickup, at)
		w.remove(self)
		w.hook("on_pickup", w.thingOf(player), starlark.String(w.nameOfItem(item)))
	}
}

func (w *World) eatCookie(player ecs.Entity) {
	health := w.health.Get(player)
	health.Now = health.Max
	w.player.Get(player).tracked = trackTicks
}

// uses tells once per key press.
func (w *World) uses(player ecs.Entity) bool {
	p := w.player.Get(player)
	using := p.using
	p.using = false
	return using
}

func (w *World) giveAmmo(hands *rules.Hands) bool {
	for _, i := range []int{hands.Slot, 1 - hands.Slot} {
		held := &hands.Slots[i]
		stats := w.gun(held.Gun)
		if held.Gun == rules.NoGun || stats.Endless || held.Spare >= 4*stats.Magazine {
			continue
		}
		held.Spare = min(held.Spare+max(1, stats.Magazine), 255)
		return true
	}
	return false
}

// takeGun fills a free hand, or on request trades the gun in use for it.
func (w *World) takeGun(player ecs.Entity, hands *rules.Hands, gun rules.Held, at rules.Place) bool {
	for i := range hands.Slots {
		if held := &hands.Slots[i]; held.Gun == gun.Gun {
			if w.gun(gun.Gun).Endless {
				return false
			}
			held.Spare = min(held.Spare+gun.Loaded+gun.Spare, 255)
			return true
		}
	}
	slot := hands.Slot
	if hands.Slots[1-slot].Gun == rules.NoGun {
		slot = 1 - slot
	} else if !w.uses(player) {
		return false
	}
	if old := hands.Slots[slot]; old.Gun != rules.NoGun {
		w.dropItem(at, Item{Kind: GunItem, Held: old})
	}
	hands.Slots[slot] = gun
	hands.Slot = slot
	hands.Reloading = false
	hands.Wait = 0
	return true
}

// lootOf is what a player loses with their life.
func (w *World) lootOf(player ecs.Entity) []Item {
	hands := w.hands.Get(player)
	var loot []Item
	for _, held := range hands.Slots {
		if held.Gun != rules.NoGun && !w.gun(held.Gun).Endless && held.Loaded+held.Spare > 0 {
			loot = append(loot, Item{Kind: GunItem, Held: held})
		}
	}
	if r := w.player.Get(player).runtime; r != NoRuntime {
		loot = append(loot, runtimeItem(r))
	}
	if hands.Boxed {
		loot = append(loot, Item{Kind: BoxItem})
	}
	return append(loot, Item{Kind: AmmoItem})
}
