package game

import (
	"math"

	"github.com/mlange-42/ark/ecs"

	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

// Clients show at most this much around the player, whatever the screen: half a width and
// half a height. The rest is for what comes into view until the next snapshots.
const (
	viewX = 800 + 250
	viewY = 450 + 250
	// Sounds come from further away.
	earshot = 1500
)

// View is all that one player may know. What is not in it never leaves the server.
type View struct {
	Self  *Self // nil while they watch
	Focus rules.Place

	Players    []SeenPlayer
	Bullets    []*Bullet
	Crates     []SeenCrate
	Graves     []SeenGrave
	Items      []SeenItem
	Beasts     []SeenBeast
	Happenings []SeenHappening
	Signs      []SeenSign
	Beacons    []Beacon
	Zones      []SeenZone
	// Dark tells that the viewer sees no further than DarkSight.
	Dark bool
}

// Self is what only the player themselves gets to know.
type Self struct {
	Custom
	rules.Place
	rules.Hands

	ID        PlayerID
	Health    int
	MaxHealth int
	Painted   bool
	Crowned   bool
	Wanted    bool
	Hidden    bool
	// Respawn is in ticks, 0 while alive.
	Respawn int
	Runtime Runtime
	// Cooldown is in ticks, until its power works again.
	Cooldown int
	Bugged   bool
	Root     int // ticks left
	Points   int
}

type SeenPlayer struct {
	rules.Place
	Custom

	ID                                 PlayerID
	Aim                                float64
	Health, MaxHealth                  int
	Gun                                rules.GunKind
	Protected, Boxed, Painted, Crowned bool
	Runtime                            Runtime
	Root                               bool
	Looks                              PlayerID // like whom: a decoy is not who it seems
}

type SeenCrate struct {
	Thing
	rules.Place
}

type SeenGrave struct {
	Thing
	rules.Place
	Grave
}

type SeenItem struct {
	Thing
	rules.Place

	Item
}

type SeenBeast struct {
	Thing
	rules.Place
	Custom

	Kind   BeastKind
	Aim    float64
	Health float64 // as a share
}

type SeenHappening struct {
	Thing
	rules.Place

	What What
}

type SeenSign struct {
	Thing
	rules.Place

	Closed bool
	Read   float64 // as a share
}

type SeenZone struct {
	Thing
	rules.Place
	Zone
}

// Beacon is somebody whom everybody can find: who is root, and who has a wish.
type Beacon struct {
	rules.Place

	ID PlayerID
}

// See looks at the world with the eyes of one player.
func (w *World) See(id PlayerID) *View {
	viewer := w.seat(id)
	if viewer == nil {
		return &View{}
	}
	v := &View{Focus: w.focus(viewer), Dark: w.schedule.dark > 0 || w.book.World.Dark}
	near := func(at rules.Place) bool {
		return math.Abs(at.X-v.Focus.X) < viewX && math.Abs(at.Y-v.Focus.Y) < viewY
	}
	// What moves cannot be seen from afar in the dark.
	inSight := func(at rules.Place) bool { return near(at) && (!v.Dark || at.Distance(v.Focus) < DarkSight) }
	if viewer.entity != (ecs.Entity{}) {
		v.Self = w.self(viewer)
	}
	for _, s := range w.seats {
		w.seePlayer(v, viewer, s, inSight)
		if s != viewer && w.alive(s) && (s.ID == w.wanted || w.player.Get(s.entity).root > 0) {
			v.Beacons = append(v.Beacons, Beacon{*w.place.Get(s.entity), s.ID})
		}
	}
	for q := w.decoys.Query(); q.Next(); {
		if t, at, d := q.Get(); inSight(*at) && w.alive(d.owner) {
			v.Players = append(v.Players, w.seeDecoy(t, *at, d))
		}
	}
	for q := w.bullets.Query(); q.Next(); {
		// Where it began may be far off when it arrives.
		if b := q.Get(); near(b.From) || near(b.flying.Place) {
			copied := *b
			v.Bullets = append(v.Bullets, &copied)
		}
	}
	for q := w.crates.Query(); q.Next(); {
		if t, at, _ := q.Get(); near(*at) {
			v.Crates = append(v.Crates, SeenCrate{*t, *at})
		}
	}
	for q := w.graves.Query(); q.Next(); {
		if t, at, g := q.Get(); near(*at) {
			v.Graves = append(v.Graves, SeenGrave{*t, *at, *g})
		}
	}
	for q := w.items.Query(); q.Next(); {
		if t, at, i := q.Get(); near(*at) {
			v.Items = append(v.Items, SeenItem{*t, *at, *i})
		}
	}
	for q := w.beasts.Query(); q.Next(); {
		if t, at, b, h := q.Get(); inSight(*at) {
			v.Beasts = append(v.Beasts, SeenBeast{Thing: *t, Place: *at, Custom: *w.custom.Get(q.Entity()), Kind: b.Kind, Aim: b.Aim, Health: float64(h.Now) / float64(h.Max)})
		}
	}
	for q := w.signs.Query(); q.Next(); {
		if t, at, s := q.Get(); near(*at) {
			v.Signs = append(v.Signs, SeenSign{*t, *at, w.tick < s.opens, s.progress(w.tick)})
		}
	}
	for q := w.zones.Query(); q.Next(); {
		if t, at, z := q.Get(); math.Abs(at.X-v.Focus.X) < viewX+z.Radius && math.Abs(at.Y-v.Focus.Y) < viewY+z.Radius {
			v.Zones = append(v.Zones, SeenZone{*t, *at, *z})
		}
	}
	for q := w.happenings.Query(); q.Next(); {
		if t, at, h := q.Get(); at.Distance(v.Focus) < earshot {
			v.Happenings = append(v.Happenings, SeenHappening{*t, *at, h.What})
		}
	}
	return v
}

func (w *World) self(s *Seat) *Self {
	p := w.player.Get(s.entity)
	self := &Self{
		ID: s.ID, Place: *w.place.Get(s.entity), Hands: *w.hands.Get(s.entity),
		Health: w.health.Get(s.entity).Now, MaxHealth: w.health.Get(s.entity).Max, Painted: p.painted > 0, Crowned: s.ID == w.leader, Wanted: s.ID == w.wanted,
		Runtime: p.runtime, Cooldown: p.cooldown, Bugged: p.bugged > 0, Root: p.root,
		Points: s.Points, Custom: *w.custom.Get(s.entity),
	}
	if w.alive(s) {
		self.Hidden = w.hidden(s) || w.disguised(s)
	} else {
		self.Respawn = p.timer
	}
	return self
}

func (w *World) seePlayer(v *View, viewer, s *Seat, near func(rules.Place) bool) {
	if s == viewer || !w.alive(s) {
		return
	}
	at := *w.place.Get(s.entity)
	if !near(at) {
		return
	}
	p, hands := w.player.Get(s.entity), w.hands.Get(s.entity)
	if w.disguised(s) {
		// The ID is the entity's own, so it looks like any other crate.
		v.Crates = append(v.Crates, SeenCrate{*w.thing.Get(s.entity), at})
		return
	}
	if w.hidden(s) && (!w.alive(viewer) || at.Distance(v.Focus) > sniffDistance) {
		return
	}
	v.Players = append(v.Players, SeenPlayer{
		ID: s.ID, Place: at, Aim: hands.Aim, Health: w.health.Get(s.entity).Now, MaxHealth: w.health.Get(s.entity).Max, Gun: hands.Held().Gun,
		Protected: hands.Protected || p.safe > 0, Boxed: hands.Boxed, Painted: p.painted > 0, Crowned: s.ID == w.leader,
		Runtime: p.runtime, Root: p.root > 0, Looks: s.ID,
		Custom: *w.custom.Get(s.entity),
	})
}

func (w *World) seeDecoy(t *Thing, at rules.Place, d *Decoy) SeenPlayer {
	owner := d.owner
	return SeenPlayer{
		ID: decoyIDs + PlayerID(t.ID), Place: at, Aim: d.aim, Health: w.health.Get(owner.entity).Now, MaxHealth: w.health.Get(owner.entity).Max,
		Gun: w.hands.Get(owner.entity).Held().Gun, Crowned: owner.ID == w.leader,
		Runtime: Golang, Looks: owner.ID, Custom: *w.custom.Get(owner.entity),
	}
}
