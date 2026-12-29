package game

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/mlange-42/ark/ecs"
	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"
	"go.starlark.net/syntax"

	"github.com/gunsurvival/gunsurvival/server/internal/law"
	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

// thing is a player, a creature or a zone in the hands of a law. Two of them are the same
// if they stand for the same thing, so a law can remember something about each.
//
// It is patient, because laws are written by somebody who cannot see the world: what is gone
// can still be asked, and what makes no sense for it does nothing.
type thing struct {
	*ref

	world  *World
	ruling *Ruling // nil in what the game hands to every law: then the call knows
}

// ref finds the entity. A new one is only there when the call into the law is over: until
// then ref keeps what shall happen to it.
type ref struct {
	id     uint32
	entity ecs.Entity
	todo   []func(ecs.Entity)
}

func (r *ref) born(e ecs.Entity) {
	if r == nil {
		return
	}
	r.entity = e
	for _, f := range r.todo {
		f(e)
	}
	r.todo = nil
}

func (w *World) thingOf(e ecs.Entity) starlark.Value {
	if e == (ecs.Entity{}) || !w.ecs.Alive(e) || w.thing.Get(e) == nil {
		return starlark.None
	}
	return &thing{world: w, ref: &ref{id: w.thing.Get(e).ID, entity: e}}
}

func (w *World) playerThing(id PlayerID) starlark.Value {
	if s := w.seat(id); s != nil {
		return w.thingOf(s.entity)
	}
	return starlark.None
}

func (t *thing) here() bool { return t.entity != (ecs.Entity{}) && t.world.ecs.Alive(t.entity) }

// do does something to it, now or as soon as it is there.
func (t *thing) do(f func(e ecs.Entity)) {
	switch {
	case t.here():
		f(t.entity)
	case t.entity == (ecs.Entity{}):
		if len(t.todo) < 50 {
			t.todo = append(t.todo, f)
		}
	default: // gone
	}
}

func (t *thing) String() string {
	if t.here() {
		return fmt.Sprintf("<%s %s>", t.world.kindOf(t.entity), t.world.title(t.entity))
	}
	return "<gone>"
}

func (*thing) Type() string            { return "thing" }
func (*thing) Freeze()                 {}
func (*thing) Truth() starlark.Bool    { return true }
func (t *thing) Hash() (uint32, error) { return t.id, nil }

func (t *thing) CompareSameType(op syntax.Token, other starlark.Value, _ int) (bool, error) {
	o, ok := other.(*thing)
	same := ok && t.id == o.id
	switch op { //nolint:exhaustive // only these make sense
	case syntax.EQL:
		return same, nil
	case syntax.NEQ:
		return !same, nil
	default:
		return false, fmt.Errorf("%s: things have no order. Sort by something about them", op)
	}
}

func (t *thing) Attr(name string) (starlark.Value, error) {
	if p, ok := properties[name]; ok {
		if !t.here() {
			return p.none, nil
		}
		return p.get(t.world, t.entity), nil
	}
	if m, ok := methods[name]; ok {
		return starlark.NewBuiltin(name, func(thread *starlark.Thread, _ *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
			about := *t
			if ruling, ok := thread.Local(rulingKey).(*Ruling); ok {
				about.ruling = ruling
			}
			return m.call(&about, name, args, kwargs)
		}), nil
	}
	return nil, nil //nolint:nilnil // that is how Starlark says that there is none
}

func (*thing) AttrNames() []string {
	all := make([]string, 0, len(properties)+len(methods))
	for name := range properties {
		all = append(all, name)
	}
	for name := range methods {
		all = append(all, name)
	}
	slices.Sort(all)
	return all
}

func (t *thing) SetField(name string, v starlark.Value) error {
	p, ok := properties[name]
	if !ok || p.set == nil {
		var can []string
		for name, p := range properties {
			if p.set != nil {
				can = append(can, name)
			}
		}
		slices.Sort(can)
		return fmt.Errorf("%s cannot be set. These can: %s", name, strings.Join(can, ", "))
	}
	change, err := p.set(t.world, v)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	t.do(change)
	return nil
}

func (w *World) kindOf(e ecs.Entity) string {
	switch {
	case w.player.Get(e) != nil:
		return "player"
	case w.beast.Get(e) != nil:
		return w.book.Creatures[w.beast.Get(e).Kind].Name
	case w.zone.Get(e) != nil:
		return "zone"
	case w.crate.Get(e) != nil:
		return crateWord
	case w.item.Get(e) != nil:
		return w.nameOfItem(*w.item.Get(e))
	case w.decoy.Get(e) != nil:
		return "decoy"
	default:
		return ""
	}
}

func (w *World) title(e ecs.Entity) string {
	if p := w.player.Get(e); p != nil {
		return p.seat.Name
	}
	return w.kindOf(e)
}

// property is something about a thing.
type property struct {
	doc  string
	none starlark.Value // for what is gone or has no such thing
	get  func(w *World, e ecs.Entity) starlark.Value
	// set checks the value and returns what it changes. nil if laws can only read it.
	set func(w *World, v starlark.Value) (func(e ecs.Entity), error)
}

type (
	settable = func(w *World, v starlark.Value) (func(e ecs.Entity), error)
	gettable = func(w *World, e ecs.Entity) starlark.Value
)

var (
	zero   = starlark.MakeInt(0)
	noText = starlark.String("")
)

func number(v float64) starlark.Value { return starlark.Float(v) }

func ofPlayer(none starlark.Value, get func(w *World, e ecs.Entity, p *Player) starlark.Value) gettable {
	return func(w *World, e ecs.Entity) starlark.Value {
		if p := w.player.Get(e); p != nil {
			return get(w, e, p)
		}
		return none
	}
}

func ofCustom(none starlark.Value, get func(c *Custom) starlark.Value) gettable {
	return func(w *World, e ecs.Entity) starlark.Value {
		if c := w.custom.Get(e); c != nil {
			return get(c)
		}
		return none
	}
}

// setCustom is what most changes are.
func setCustom[T any](read func(v starlark.Value) (T, error), change func(c *Custom, v T)) settable {
	return func(w *World, v starlark.Value) (func(e ecs.Entity), error) {
		value, err := read(v)
		if err != nil {
			return nil, err
		}
		by := w.calling
		return func(e ecs.Entity) {
			if c := w.custom.Get(e); c != nil {
				change(c, value)
				c.law = by
				w.refresh(e)
			}
		}, nil
	}
}

func within(low, high float64) func(v starlark.Value) (float64, error) {
	return func(v starlark.Value) (float64, error) {
		f, ok := starlark.AsFloat(v)
		if !ok || !finite(f) {
			return 0, fmt.Errorf("must be a number, not %s", v)
		}
		return max(low, min(f, high)), nil
	}
}

func textUpTo(most int) func(v starlark.Value) (string, error) {
	return func(v starlark.Value) (string, error) {
		if v == starlark.None {
			return "", nil
		}
		if s, ok := starlark.AsString(v); ok {
			return law.CleanText(s, most), nil
		}
		return law.CleanText(v.String(), most), nil
	}
}

func aLook(v starlark.Value) (string, error) {
	s, _ := starlark.AsString(v)
	if s != "" && !law.IsLook(s) {
		return "", fmt.Errorf("%s is not a look: an emoji, \"sprite:<name>\", \"pic:<id>\", or \"\" for its own", v)
	}
	return s, nil
}

func aColor(v starlark.Value) (string, error) {
	s, _ := starlark.AsString(v)
	if s != "" && !law.IsColor(s) {
		return "", fmt.Errorf("%s is not a color such as \"#ff8800\", or \"\"", v)
	}
	return s, nil
}

func percent(v float64) int { return int(math.Round(v * 100)) }

func degrees(radians float64) float64 { return radians * 180 / math.Pi }
func radians(degrees float64) float64 { return degrees * math.Pi / 180 }

// changeHealth sets it for the living. Nobody dies or comes back that way.
func changeHealth(w *World, v starlark.Value) (func(e ecs.Entity), error) {
	to, err := within(1, 20_000)(v)
	return func(e ecs.Entity) {
		if h := w.health.Get(e); h != nil && h.Now > 0 {
			h.Now = min(h.Max, int(to))
		}
	}, err
}

const (
	mostLabel  = 24
	mostBeacon = 12
	mostStatus = 40
	mostSaid   = 80
)

// properties are the attributes of a thing. [ScriptReference] prints them.
var properties map[string]property

func init() { //nolint:gochecknoinits // the table refers to functions that read it
	properties = map[string]property{
		"id":   {doc: "a number that no other thing has", none: zero, get: func(w *World, e ecs.Entity) starlark.Value { return starlark.MakeUint(uint(w.thing.Get(e).ID)) }},
		"kind": {doc: "\"player\", \"zone\", or the name of the creature or thing", none: noText, get: func(w *World, e ecs.Entity) starlark.Value { return starlark.String(w.kindOf(e)) }},
		"name": {doc: "of a player, else the kind", none: noText, get: func(w *World, e ecs.Entity) starlark.Value { return starlark.String(w.title(e)) }},
		"x":    {doc: "", none: number(0), get: func(w *World, e ecs.Entity) starlark.Value { return number(w.place.Get(e).X) }},
		"y":    {doc: "down is more", none: number(0), get: func(w *World, e ecs.Entity) starlark.Value { return number(w.place.Get(e).Y) }},
		"bot":  {doc: "True for a player whom the server plays, because nobody else is there. Bots know what they see and nothing about your law: tell them in on_bot", none: starlark.False, get: isBot},
		"alive": {doc: "", none: starlark.False, get: func(w *World, e ecs.Entity) starlark.Value {
			h := w.health.Get(e)
			return starlark.Bool(h == nil || h.Now > 0)
		}},
		"health": {doc: "", none: zero, set: changeHealth, get: func(w *World, e ecs.Entity) starlark.Value {
			if h := w.health.Get(e); h != nil {
				return starlark.MakeInt(h.Now)
			}
			return zero
		}},
		"max_health": {
			doc: "", none: zero,
			get: func(w *World, e ecs.Entity) starlark.Value {
				if h := w.health.Get(e); h != nil {
					return starlark.MakeInt(h.Max)
				}
				return zero
			},
			set: func(w *World, v starlark.Value) (func(e ecs.Entity), error) {
				to, err := within(1, 20_000)(v)
				by := w.calling
				return func(e ecs.Entity) {
					if h := w.health.Get(e); h != nil && w.custom.Get(e) != nil {
						if w.player.Get(e) != nil {
							to = min(to, mostPlayerHealth)
						}
						scale(h, int(to))
						w.custom.Get(e).law = by
					}
				}, err
			},
		},
		"aim": {doc: "degrees: 0 is right, 90 down", none: number(0), get: func(w *World, e ecs.Entity) starlark.Value {
			if h := w.hands.Get(e); h != nil {
				return number(degrees(h.Aim))
			}
			if b := w.beast.Get(e); b != nil {
				return number(degrees(b.Aim))
			}
			return number(0)
		}},
		"gun": {doc: "name of the one in the hands, or \"\"", none: noText, get: ofPlayer(noText, func(w *World, e ecs.Entity, _ *Player) starlark.Value {
			return starlark.String(w.gunName(w.hands.Get(e).Held().Gun))
		})},
		"guns": {doc: "names of both", none: starlark.Tuple{}, get: ofPlayer(starlark.Tuple{}, gunsOf)},
		ammoWord: {doc: "rounds in the gun", none: zero, get: ofPlayer(zero, func(w *World, e ecs.Entity, _ *Player) starlark.Value {
			return starlark.MakeInt(w.hands.Get(e).Held().Loaded)
		}), set: setAmmo},
		"kills":  {doc: "", none: zero, get: ofPlayer(zero, func(_ *World, _ ecs.Entity, p *Player) starlark.Value { return starlark.MakeInt(p.seat.Kills) }), set: setKills},
		"streak": {doc: "kills since the last death", none: zero, get: ofPlayer(zero, func(_ *World, _ ecs.Entity, p *Player) starlark.Value { return starlark.MakeInt(p.seat.Streak) })},
		"points": {doc: "what laws cost", none: zero, get: ofPlayer(zero, func(_ *World, _ ecs.Entity, p *Player) starlark.Value { return starlark.MakeInt(p.seat.Points) })},
		law.MindStill: {doc: "seconds since the last step", none: number(0), get: ofPlayer(number(0), func(_ *World, _ ecs.Entity, p *Player) starlark.Value {
			return number(float64(p.still) / rules.TickRate)
		})},
		"crowned": {doc: "has the longest streak", none: starlark.False, get: ofPlayer(starlark.False, func(w *World, _ ecs.Entity, p *Player) starlark.Value { return starlark.Bool(p.seat.ID == w.leader) })},
		"hidden": {doc: "in a bush, or invisible", none: starlark.False, get: ofPlayer(starlark.False, func(w *World, _ ecs.Entity, p *Player) starlark.Value {
			return starlark.Bool(w.alive(p.seat) && w.hidden(p.seat))
		})},
		"boxed":   {doc: "wears a crate", none: starlark.False, get: ofPlayer(starlark.False, func(w *World, e ecs.Entity, _ *Player) starlark.Value { return starlark.Bool(w.hands.Get(e).Boxed) })},
		"painted": {doc: "", none: starlark.False, get: ofPlayer(starlark.False, func(_ *World, _ ecs.Entity, p *Player) starlark.Value { return starlark.Bool(p.painted > 0) })},
		"frozen":  {doc: "", none: starlark.False, get: ofPlayer(starlark.False, func(w *World, e ecs.Entity, _ *Player) starlark.Value { return starlark.Bool(w.hands.Get(e).Frozen) })},
		"runtime": {doc: "go, java, node, python, rust, php or \"\"", none: noText, get: ofPlayer(noText, func(_ *World, _ ecs.Entity, p *Player) starlark.Value {
			return starlark.String(runtimeNames[p.runtime])
		}), set: setRuntime},
		"look":   {doc: "an emoji, \"sprite:...\", \"pic:...\", or \"\" for its own", none: noText, get: ofCustom(noText, func(c *Custom) starlark.Value { return starlark.String(c.Look) }), set: setCustom(aLook, func(c *Custom, v string) { c.Look = v })},
		"label":  {doc: "text over its head, up to 24 characters", none: noText, get: zoneText, set: setLabel},
		"tint":   {doc: "a color, or \"\". Players also get a ring of it, which shows teams well", none: noText, get: ofCustom(noText, func(c *Custom) starlark.Value { return starlark.String(c.Tint) }), set: setCustom(aColor, func(c *Custom, v string) { c.Tint = v })},
		"status": {doc: "how a player stands in this law, up to 40 characters: a score, what they carry, the seconds left. Only they see it, always, below the name of the law, also while they are dead. For what all share, such as the score of two teams, set it for all players(alive=False)", none: noText, get: statusText, set: setStatus},
		"beacon": {doc: "what an arrow at the edge of everybody's screen says that points to it, in its tint, up to 12 characters, such as \"FLAG\"; \"\" for none. For what all have to find: a flag, a goal, whoever has the bomb. Also of a zone", none: noText, get: beaconText, set: setBeacon},
		"team":   {doc: "players in the same one, 1..9, cannot hurt each other; 0 is none", none: zero, get: ofCustom(zero, func(c *Custom) starlark.Value { return starlark.MakeInt(c.Team) }), set: setCustom(within(0, 9), func(c *Custom, v float64) { c.Team = int(v) })},
		"pace":   {doc: "times the normal speed, 0..4", none: number(1), get: ofCustom(number(1), func(c *Custom) starlark.Value { return number(float64(c.Pace) / 100) }), set: setCustom(within(0, 4), func(c *Custom, v float64) { c.Pace = percent(v) })},
		"size":   {doc: "times the normal size, 0.3..3", none: number(1), get: ofCustom(number(1), func(c *Custom) starlark.Value { return number(float64(c.Size) / 100) }), set: setCustom(within(0.3, 3), func(c *Custom, v float64) { c.Size = percent(v) })},
		"owner":  {doc: "of a creature: whom it belongs to and does not hurt. A player or None", none: starlark.None, get: ownerOf, set: setOwner},
		"target": {doc: "of a creature with a mind from a law: the only player it goes for", none: starlark.None, get: targetOf, set: setTarget},
		"mind":   {doc: "of a creature: " + strings.Join(law.Minds, ", "), none: noText, get: mindOf, set: setMind},
	}
}

const mostPlayerHealth = 1000

func gunsOf(w *World, e ecs.Entity, _ *Player) starlark.Value {
	var all starlark.Tuple
	for _, held := range w.hands.Get(e).Slots {
		if held.Gun != rules.NoGun {
			all = append(all, starlark.String(w.gunName(held.Gun)))
		}
	}
	return all
}

func setAmmo(w *World, v starlark.Value) (func(e ecs.Entity), error) {
	to, err := within(0, 255)(v)
	return func(e ecs.Entity) {
		if h := w.hands.Get(e); h != nil {
			h.Held().Loaded = min(int(to), w.gun(h.Held().Gun).Magazine)
		}
	}, err
}

func setKills(w *World, v starlark.Value) (func(e ecs.Entity), error) {
	to, err := within(0, 9999)(v)
	return func(e ecs.Entity) {
		if p := w.player.Get(e); p != nil {
			p.seat.Kills = int(to)
			w.rosterChanged = true
		}
	}, err
}

func setRuntime(w *World, v starlark.Value) (func(e ecs.Entity), error) {
	s, _ := starlark.AsString(v)
	at := slices.Index(runtimeNames[:], s)
	if at < 0 {
		return nil, fmt.Errorf("%s is not one of %s", v, strings.Join(runtimeNames[1:], ", "))
	}
	return func(e ecs.Entity) {
		if p := w.player.Get(e); p != nil {
			p.runtime = Runtime(at)
			w.refresh(e)
		}
	}, nil
}

func zoneText(w *World, e ecs.Entity) starlark.Value {
	if z := w.zone.Get(e); z != nil {
		return starlark.String(z.Label)
	}
	if c := w.custom.Get(e); c != nil {
		return starlark.String(c.Label)
	}
	return noText
}

func beaconText(w *World, e ecs.Entity) starlark.Value {
	if z := w.zone.Get(e); z != nil {
		return starlark.String(z.Beacon)
	}
	if c := w.custom.Get(e); c != nil {
		return starlark.String(c.Beacon)
	}
	return noText
}

func statusText(w *World, e ecs.Entity) starlark.Value {
	if p := w.player.Get(e); p != nil {
		return starlark.String(p.seat.status[w.calling])
	}
	return noText
}

func setStatus(w *World, v starlark.Value) (func(e ecs.Entity), error) {
	text, _ := textUpTo(mostStatus)(v)
	by := w.calling
	return func(e ecs.Entity) {
		p := w.player.Get(e)
		if p == nil {
			return
		}
		if p.seat.status == nil {
			p.seat.status = map[uint32]string{}
		}
		p.seat.status[by] = text
	}, nil
}

func setBeacon(w *World, v starlark.Value) (func(e ecs.Entity), error) {
	text, _ := textUpTo(mostBeacon)(v)
	by := w.calling
	return func(e ecs.Entity) {
		if z := w.zone.Get(e); z != nil {
			z.Beacon = text
		} else if c := w.custom.Get(e); c != nil {
			c.Beacon, c.law = text, by
		}
	}, nil
}

func setLabel(w *World, v starlark.Value) (func(e ecs.Entity), error) {
	text, _ := textUpTo(mostLabel)(v)
	by := w.calling
	return func(e ecs.Entity) {
		if z := w.zone.Get(e); z != nil {
			z.Label = text
		} else if c := w.custom.Get(e); c != nil {
			c.Label, c.law = text, by
		}
	}, nil
}

func (w *World) seatThing(s *Seat) starlark.Value {
	if s == nil {
		return starlark.None
	}
	return w.thingOf(s.entity)
}

func ownerOf(w *World, e ecs.Entity) starlark.Value {
	if b := w.beast.Get(e); b != nil {
		return w.seatThing(b.owner)
	}
	return starlark.None
}

func targetOf(w *World, e ecs.Entity) starlark.Value {
	if b := w.beast.Get(e); b != nil {
		return w.seatThing(b.target)
	}
	return starlark.None
}

func mindOf(w *World, e ecs.Entity) starlark.Value {
	b := w.beast.Get(e)
	switch {
	case b == nil:
		return noText
	case b.mind != "":
		return starlark.String(b.mind)
	default:
		return starlark.String(w.book.Creatures[b.Kind].Mind)
	}
}

// playerOf reads a player or None.
func (w *World) playerOf(v starlark.Value) (*Seat, error) {
	if v == nil || v == starlark.None {
		return nil, nil //nolint:nilnil // nobody
	}
	t, ok := v.(*thing)
	if !ok {
		return nil, fmt.Errorf("must be a player or None, not %s", v)
	}
	if t.here() {
		if p := w.player.Get(t.entity); p != nil {
			return p.seat, nil
		}
		if b := w.beast.Get(t.entity); b != nil {
			return b.owner, nil
		}
	}
	return nil, nil //nolint:nilnil // nobody any more
}

func setOwner(w *World, v starlark.Value) (func(e ecs.Entity), error) {
	s, err := w.playerOf(v)
	return func(e ecs.Entity) {
		if b := w.beast.Get(e); b != nil {
			b.owner = s
		}
	}, err
}

func setTarget(w *World, v starlark.Value) (func(e ecs.Entity), error) {
	s, err := w.playerOf(v)
	return func(e ecs.Entity) {
		if b := w.beast.Get(e); b != nil {
			b.target = s
		}
	}, err
}

func setMind(w *World, v starlark.Value) (func(e ecs.Entity), error) {
	s, _ := starlark.AsString(v)
	if !slices.Contains(law.Minds, s) {
		return nil, fmt.Errorf("%s is not one of %s", v, strings.Join(law.Minds, ", "))
	}
	by := w.calling
	return func(e ecs.Entity) {
		if b := w.beast.Get(e); b != nil {
			b.mind, w.custom.Get(e).law = s, by
			w.mind.Get(e).Think = (*World).mindful
		}
	}, nil
}

// bulletValue is what a law gets to know about a bullet. It is over by then.
func (w *World) bulletValue(b *Bullet) starlark.Value {
	owner := w.playerThing(b.By.Player)
	if owner == starlark.None {
		owner = w.thingOf(b.shooter) // a creature
	}
	return starlarkstruct.FromStringDict(starlark.String("bullet"), starlark.StringDict{
		"x": number(b.flying.X), "y": number(b.flying.Y), "angle": number(degrees(b.Angle)),
		"gun": starlark.String(w.gunName(b.By.Gun)), "owner": owner, "hit": w.thingOf(b.hit),
	})
}
