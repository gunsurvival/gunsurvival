package match

import (
	"math"

	"github.com/gunsurvival/gunsurvival/netcode"
	"github.com/gunsurvival/gunsurvival/server/internal/game"
	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

const (
	snapshotEvery = 2 // ticks: 30 snapshots per second

	moveStep     = 1.0 / 127
	positionStep = 1.0 / 16

	// A birth travels as its tick modulo this, more than any bullet lives.
	bornWraps = 256

	// maxID is far more than one room ever needs before it restarts. IDs start again after it.
	maxID = 1<<24 - 1

	maxCount = 255 // of ammo, or ticks
	maxKind  = 15  // items and runtimes each have fewer
	maxGun   = rules.MaxGuns - 1
	maxBeast = 63
	maxWord  = game.MaxWords
	// In percent, of what laws make larger or faster.
	maxSize = 300
	maxPace = 1000
	// Health of players, whatever laws say.
	mostHealth = 1000

	pushStep = 1.0 / 64

	maxCooldown = 600 // ticks
)

// The kinds of entities, by their place in realtime.Entities.
const (
	selfKind = iota
	focusKind
	playerKind
	bulletKind
	crateKind
	graveKind
	itemKind
	beastKind
	happeningKind
	signKind
	beaconKind
	zoneKind
)

// realtime names what travels. The client's types in client/src/game use the same names.
// Apply and Capture list the values in the same order.
func realtime(size float64) netcode.Realtime {
	x, y := netcode.Range("x", 0, size, positionStep), netcode.Range("y", 0, size, positionStep)
	place := func(more ...netcode.Field) []netcode.Field { return append([]netcode.Field{x, y}, more...) }
	still := func(more ...netcode.Field) []netcode.Field {
		return append([]netcode.Field{fixed(x), fixed(y)}, more...)
	}
	// Numbers of words: see [game.World.Word].
	look, label, tint := netcode.Count("look", maxWord), netcode.Count("label", maxWord), netcode.Count("tint", maxWord)
	push := func(name string) netcode.Field {
		return fixed(netcode.Range(name, -rules.MaxStep, rules.MaxStep, pushStep))
	}
	return netcode.Realtime{
		TickRate:      rules.TickRate,
		SnapshotEvery: snapshotEvery,
		Input: []netcode.Field{
			netcode.Range("moveX", -1, 1, moveStep),
			netcode.Range("moveY", -1, 1, moveStep),
			netcode.Angle("aim"),
			netcode.Flag("shoot"),
			netcode.Flag("reload"),
			netcode.Flag("swap"),
			netcode.Flag("use"),
			netcode.Flag("taunt"),
			netcode.Flag("power"),
		},
		Entities: []netcode.Kind{
			// Only the player themselves gets this.
			selfKind: {Name: "self", Fields: place(
				netcode.Angle("aim"),
				netcode.Flag("slot"),
				netcode.Count("wait", maxCount),
				netcode.Flag("reloading"),
				netcode.Count("shots", 255),
				netcode.Flag("protected"),
				netcode.Flag("boxed"),
				netcode.Count("gun0", maxGun), netcode.Count("loaded0", maxCount), netcode.Count("spare0", maxCount),
				netcode.Count("gun1", maxGun), netcode.Count("loaded1", maxCount), netcode.Count("spare1", maxCount),
				netcode.Count("pace", maxPace),
				netcode.Count("size", maxSize),
				netcode.Flag("frozen"),
				push("pushX"), push("pushY"), push("slideX"), push("slideY"),
				netcode.Count("health", mostHealth), fixed(netcode.Count("maxHealth", mostHealth)),
				netcode.Flag("painted"),
				netcode.Flag("crowned"),
				netcode.Flag("wanted"),
				netcode.Flag("hidden"),
				netcode.Count("respawn", maxCount),
				netcode.Count("runtime", maxKind),
				netcode.Count("cooldown", maxCooldown),
				netcode.Flag("bugged"),
				netcode.Count("root", maxCooldown),
				netcode.Flag("tracked"),
				netcode.Count("points", 1023),
				look, label, tint,
			)},
			// Where the camera looks while the player does not live.
			focusKind: {Name: "focus", Fields: place(netcode.Flag("dark"), netcode.Flag("still"))},
			playerKind: {Name: "player", Fields: place(
				netcode.Angle("aim"),
				fixed(netcode.Count("health", mostHealth)), fixed(netcode.Count("maxHealth", mostHealth)),
				netcode.Count("gun", maxGun),
				netcode.Flag("protected"),
				netcode.Flag("boxed"),
				netcode.Flag("painted"),
				netcode.Flag("crowned"),
				netcode.Count("runtime", maxKind),
				netcode.Flag("root"),
				netcode.Count("looks", maxID),
				netcode.Count("size", maxSize),
				look, label, tint,
			)},
			bulletKind: {Name: "bullet", Fields: still(
				fixed(netcode.Angle("angle")),
				netcode.Count("gun", maxGun),
				netcode.Count("owner", maxID),
				netcode.Count("born", bornWraps-1),
				netcode.Count("ended", rules.MaxLife),
				netcode.Flag("fired"),
			)},
			crateKind: {Name: "crate", Fields: still()},
			graveKind: {Name: "grave", Fields: still(
				netcode.Count("owner", maxID),
				netcode.Count("epitaph", game.Epitaphs),
				netcode.Count("law", maxWord), // instead of an owner
			)},
			itemKind: {Name: "item", Fields: still(
				netcode.Count("kind", maxKind),
				netcode.Count("which", maxGun), // gun or runtime
			)},
			beastKind: {Name: "beast", Fields: place(
				netcode.Count("kind", maxBeast),
				netcode.Angle("aim"),
				fixed(netcode.Count("health", 100)), // percent
				netcode.Count("size", maxSize),
				look, label, tint,
			)},
			happeningKind: {Name: "happening", Fields: still(netcode.Count("what", 31))},
			signKind: {Name: "sign", Fields: still(
				netcode.Flag("closed"),
				netcode.Count("read", 100), // percent
			)},
			// Those whom everybody can find, wherever they are.
			beaconKind: {Name: "beacon", Fields: place(netcode.Count("player", maxID), label, netcode.Count("color", maxWord))},
			zoneKind: {Name: "zone", Fields: place(
				netcode.Count("radius", 2000),
				netcode.Count("color", maxWord), label,
			)},
		},
	}
}

// fixed marks a field that never changes, or that jumps, so there is nothing to blend.
func fixed(f netcode.Field) netcode.Field {
	f.Discrete = true
	return f
}

func inputOf(in []float64) game.Input {
	return game.Input{
		MoveX: in[0], MoveY: in[1], Aim: in[2],
		Shoot: in[3] != 0, Reload: in[4] != 0, Swap: in[5] != 0,
		Use: in[6] != 0, Taunt: in[7] != 0, Power: in[8] != 0,
	}
}

// words are the numbers of the texts in c, in the order look, label, tint.
func (m *match) words(c *game.Custom) (look, label, tint float64) {
	return float64(m.world.Word(c.Look)), float64(m.world.Word(c.Label)), float64(m.world.Word(c.Tint))
}

func (m *match) see(v *game.View, s *netcode.Snapshot) {
	if me := v.Self; me != nil {
		first, second := me.Slots[0], me.Slots[1]
		look, label, tint := m.words(&me.Custom)
		s.Add(selfKind, uint32(me.ID), me.X, me.Y, me.Aim,
			float64(me.Slot), float64(me.Wait), bit(me.Reloading), float64(me.Shots), bit(me.Protected), bit(me.Boxed),
			float64(first.Gun), float64(first.Loaded), float64(first.Spare),
			float64(second.Gun), float64(second.Loaded), float64(second.Spare), float64(me.Hands.Pace), float64(me.Hands.Size), bit(me.Frozen),
			me.PushX, me.PushY, me.SlideX, me.SlideY,
			float64(me.Health), float64(me.MaxHealth), bit(me.Painted), bit(me.Crowned), bit(me.Wanted), bit(me.Hidden), float64(me.Respawn),
			float64(me.Runtime), float64(me.Cooldown), bit(me.Bugged), float64(me.Root), bit(me.Tracked), float64(me.Points), look, label, tint)
	}
	s.Add(focusKind, 1, v.Focus.X, v.Focus.Y, bit(v.Dark), bit(v.Still))
	for i := range v.Players {
		p := &v.Players[i]
		look, label, tint := m.words(&p.Custom)
		s.Add(playerKind, uint32(p.ID), p.X, p.Y, p.Aim, float64(p.Health), float64(p.MaxHealth), float64(p.Gun),
			bit(p.Protected), bit(p.Boxed), bit(p.Painted), bit(p.Crowned), float64(p.Runtime), bit(p.Root), float64(p.Looks),
			float64(p.Custom.Size), look, label, tint)
	}
	for _, b := range v.Bullets {
		s.Add(bulletKind, b.ID&maxID, b.From.X, b.From.Y, b.Angle, float64(b.By.Gun),
			float64(b.By.Player), float64(b.Born%bornWraps), float64(b.Ended), bit(b.Fired))
	}
	for _, c := range v.Crates {
		s.Add(crateKind, c.ID&maxID, c.X, c.Y)
	}
	for _, g := range v.Graves {
		s.Add(graveKind, g.ID&maxID, g.X, g.Y, float64(g.Owner), float64(g.Epitaph), float64(m.world.Word(g.Law)))
	}
	for _, i := range v.Items {
		which := float64(i.Held.Gun)
		if i.Kind == game.RuntimeItem {
			which = float64(i.Runtime)
		}
		s.Add(itemKind, i.ID&maxID, i.X, i.Y, float64(i.Kind), which)
	}
	for i := range v.Beasts {
		b := &v.Beasts[i]
		look, label, tint := m.words(&b.Custom)
		s.Add(beastKind, b.ID&maxID, b.X, b.Y, float64(b.Kind), b.Aim, 100*b.Health, float64(b.Custom.Size), look, label, tint)
	}
	for _, h := range v.Happenings {
		s.Add(happeningKind, h.ID&maxID, h.X, h.Y, float64(h.What))
	}
	for _, sign := range v.Signs {
		s.Add(signKind, sign.ID&maxID, sign.X, sign.Y, bit(sign.Closed), math.Floor(100*sign.Read))
	}
	for _, r := range v.Beacons {
		s.Add(beaconKind, r.ID&maxID, r.X, r.Y, float64(r.Player), float64(m.world.Word(r.Text)), float64(m.world.Word(r.Color)))
	}
	for _, z := range v.Zones {
		s.Add(zoneKind, z.ID&maxID, z.X, z.Y, z.Radius, float64(m.world.Word(z.Color)), float64(m.world.Word(z.Label)))
	}
}

func bit(b bool) float64 {
	if b {
		return 1
	}
	return 0
}
