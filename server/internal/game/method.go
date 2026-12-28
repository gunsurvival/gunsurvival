package game

import (
	"fmt"
	"math"

	"github.com/mlange-42/ark/ecs"
	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"

	"github.com/gunsurvival/gunsurvival/server/internal/law"
	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

// method is something that a law can do to a thing.
type method struct {
	usage string
	doc   string
	call  func(t *thing, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error)
}

// What the reference says about arguments.
const (
	takesPlace = "(x, y)"
	takesOther = "(other)"
)

// numbers are what most methods take.
type numbers struct {
	names  []string
	values []float64
}

func (n numbers) read(name string, args starlark.Tuple, kwargs []starlark.Tuple) error {
	pairs := make([]any, 0, 2*len(n.names))
	raw := make([]starlark.Value, len(n.names))
	for i := range n.names {
		pairs = append(pairs, n.names[i], &raw[i])
	}
	if err := starlark.UnpackArgs(name, args, kwargs, pairs...); err != nil {
		return err
	}
	for i, v := range raw {
		if v == nil {
			continue
		}
		f, ok := starlark.AsFloat(v)
		if !ok || !finite(f) {
			return fmt.Errorf("%s: %s must be a number, not %s", name, n.names[i], v)
		}
		n.values[i] = f
	}
	return nil
}

// simple is a method that takes numbers, some of them with a default, and returns nothing.
func simple(names []string, defaults []float64, f func(w *World, e ecs.Entity, v []float64)) func(*thing, string, starlark.Tuple, []starlark.Tuple) (starlark.Value, error) {
	return func(t *thing, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
		n := numbers{names: append([]string{}, names...), values: append([]float64{}, defaults...)}
		for i := range n.names {
			n.names[i] += "?"
		}
		if err := n.read(name, args, kwargs); err != nil {
			return nil, err
		}
		t.do(func(e ecs.Entity) { f(t.world, e, n.values) })
		return starlark.None, nil
	}
}

func inTicks(seconds float64) int { return int(max(0, min(seconds, 600)) * rules.TickRate) }

func livingPlayer(f func(w *World, e ecs.Entity, p *Player, v []float64)) func(w *World, e ecs.Entity, v []float64) {
	return func(w *World, e ecs.Entity, v []float64) {
		if p := w.player.Get(e); p != nil && w.alive(p.seat) {
			f(w, e, p, v)
		}
	}
}

var methods map[string]method

func init() { //nolint:gochecknoinits // the table refers to functions that read it
	seconds := []string{"seconds"}
	methods = map[string]method{
		"hurt": {"(damage, by=None)", "with everything that protects from damage; by gets the kill", hurtThing},
		"kill": {"(by=None)", "a player or a creature, whatever protects them", killThing},
		"heal": {"(amount=1000)", "", simple([]string{"amount"}, []float64{1000}, func(w *World, e ecs.Entity, v []float64) {
			if h := w.health.Get(e); h != nil && h.Now > 0 {
				h.Now = max(1, min(h.Max, h.Now+int(clamp(v[0], mostHealth))))
			}
		})},
		"remove": {"()", "a creature, zone, item or crate, without a death", simple(nil, nil, func(w *World, e ecs.Entity, _ []float64) {
			if w.player.Get(e) == nil {
				w.remove(e)
			}
		})},
		"push": {takesPlace, "slide off, units per second at first: 600 is a shove, 2000 far. Also crates and items, which jump there", simple([]string{"x", "y"}, []float64{0, 0}, func(w *World, e ecs.Entity, v []float64) {
			w.push(e, clamp(v[0], 6000), clamp(v[1], 6000))
		})},
		"push_from": {"(other, speed=600)", "away from another thing, or towards it with a speed below 0", pushFrom},
		"teleport":  {takesPlace, "to the nearest free place there", simple([]string{"x", "y"}, []float64{0, 0}, teleport)},
		"give":      {"(thing)", "into the hands of a player, such as a gun, \"medkit\", \"box\", \"sudo\" or \"java\"", giveThing},
		"disarm":    {"()", "takes all guns, also the first one", simple(nil, nil, livingPlayer(func(w *World, e ecs.Entity, _ *Player, _ []float64) { w.hands.Get(e).Slots = [2]rules.Held{} }))},
		"drop_gun":  {"()", "lets go of the gun in use, for others to take", simple(nil, nil, dropGun)},
		"freeze": {"(seconds=2)", "can only look around", simple(seconds, []float64{2}, livingPlayer(func(w *World, e ecs.Entity, p *Player, v []float64) {
			p.frozen = min(inTicks(v[0]), 10*rules.TickRate)
			w.hands.Get(e).Frozen = p.frozen > 0
		}))},
		"protect": {"(seconds=3)", "nothing hurts them", simple(seconds, []float64{3}, livingPlayer(func(_ *World, _ ecs.Entity, p *Player, v []float64) { p.safe = inTicks(v[0]) }))},
		"hide":    {"(seconds=5)", "invisible to who is not very near", simple(seconds, []float64{5}, livingPlayer(func(_ *World, _ ecs.Entity, p *Player, v []float64) { p.invisible = inTicks(v[0]) }))},
		"paint":   {"(seconds=9)", "covered in paint, and so is their screen", simple(seconds, []float64{9}, livingPlayer(func(_ *World, _ ecs.Entity, p *Player, v []float64) { p.painted = inTicks(v[0]) }))},
		"say":     {"(text, seconds=3)", "a speech bubble, up to 80 characters", say},
		"dist":    {takesOther, "to another thing, between the middles. Returns a number", distance},
		"angle_to": {takesOther, "degrees. Returns a number", func(t *thing, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
			from, to, err := t.both(name, args, kwargs)
			return number(degrees(math.Atan2(to.Y-from.Y, to.X-from.X))), err
		}},
		law.MindShoot: {"(gun=\"revolver\", angle=None)", "one shot from where it is, by default where it aims; its owner gets the kill", shootFrom},
		"follow":      {takesOther, "of a zone: moves along with a thing, or stops with None", followThing},
	}
}

func hurtThing(t *thing, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var amount, who starlark.Value
	if err := starlark.UnpackArgs(name, args, kwargs, "damage", &amount, "by?", &who); err != nil {
		return nil, err
	}
	damage, err := within(0, mostHealth)(amount)
	if err != nil {
		return nil, fmt.Errorf("damage: %w", err)
	}
	by, err := t.blame(who)
	if err != nil {
		return nil, err
	}
	t.do(func(e ecs.Entity) { t.world.hurt(e, int(math.Round(damage)), by) })
	return starlark.None, nil
}

func (t *thing) blame(who starlark.Value) (Blame, error) {
	by := Blame{Cause: ByLaw}
	if t.ruling != nil && t.ruling.Law != nil {
		by.What = t.ruling.Name
	}
	s, err := t.world.playerOf(who)
	if s != nil {
		by.Player = s.ID
	}
	return by, err
}

func killThing(t *thing, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var who starlark.Value
	if err := starlark.UnpackArgs(name, args, kwargs, "by?", &who); err != nil {
		return nil, err
	}
	by, err := t.blame(who)
	t.do(func(e ecs.Entity) {
		if h := t.world.health.Get(e); h != nil && h.Now > 0 {
			h.Now = 0
			t.world.die(e, by)
		}
	})
	return starlark.None, err
}

// placeOf reads a thing or a pair of numbers.
func placeOf(w *World, v starlark.Value) (rules.Place, error) {
	if t, ok := v.(*thing); ok {
		if t.here() {
			return *w.place.Get(t.entity), nil
		}
		return rules.Place{}, nil
	}
	var x, y starlark.Value
	if pair, ok := v.(starlark.Indexable); ok && pair.Len() == 2 {
		x, y = pair.Index(0), pair.Index(1)
	} else if s, ok := v.(*starlarkstruct.Struct); ok { // a bullet, a bush or a rock
		x, _ = s.Attr("x")
		y, _ = s.Attr("y")
	}
	atX, okX := starlark.AsFloat(x)
	atY, okY := starlark.AsFloat(y)
	if okX && okY && finite(atX) && finite(atY) {
		return rules.Place{X: atX, Y: atY}, nil
	}
	return rules.Place{}, fmt.Errorf("must be a thing or (x, y), not %s", v)
}

func (t *thing) both(name string, args starlark.Tuple, kwargs []starlark.Tuple) (from, to rules.Place, err error) {
	var other starlark.Value
	if err = starlark.UnpackArgs(name, args, kwargs, "other", &other); err != nil {
		return from, to, err
	}
	if t.here() {
		from = *t.world.place.Get(t.entity)
	}
	to, err = placeOf(t.world, other)
	return from, to, err
}

func distance(t *thing, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	from, to, err := t.both(name, args, kwargs)
	return number(from.Distance(to)), err
}

func pushFrom(t *thing, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var other, raw starlark.Value = nil, starlark.MakeInt(600)
	if err := starlark.UnpackArgs(name, args, kwargs, "other", &other, "speed?", &raw); err != nil {
		return nil, err
	}
	from, err := placeOf(t.world, other)
	if err != nil {
		return nil, err
	}
	speed, err := within(-6000, 6000)(raw)
	t.do(func(e ecs.Entity) {
		at := *t.world.place.Get(e)
		if d := at.Distance(from); d > 1 {
			t.world.push(e, (at.X-from.X)/d*speed, (at.Y-from.Y)/d*speed)
		}
	})
	return starlark.None, err
}

func teleport(w *World, e ecs.Entity, v []float64) {
	radius := 40.0
	if b := w.body.Get(e); b != nil {
		radius = b.Radius
	}
	to := rules.Place{X: v[0], Y: v[1]}
	w.withoutCrate(e, func() { to = w.within(to, radius) })
	if w.trail.Get(e) != nil {
		w.moveTo(e, to)
	} else {
		*w.place.Get(e) = to
	}
}

// within is the nearest place that something can be at.
func (w *World) within(at rules.Place, radius float64) rules.Place {
	at.X = max(radius, min(at.X, w.Map.Size-radius))
	at.Y = max(radius, min(at.Y, w.Map.Size-radius))
	return w.Map.PushOut(at, radius)
}

func giveThing(t *thing, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var what string
	if err := starlark.UnpackArgs(name, args, kwargs, "thing", &what); err != nil {
		return nil, err
	}
	if _, ok := t.world.itemOf(what); !ok {
		return nil, fmt.Errorf("give: there is no %q", what)
	}
	t.do(func(e ecs.Entity) {
		if p := t.world.player.Get(e); p != nil && t.world.alive(p.seat) {
			t.world.give(e, what)
		}
	})
	return starlark.None, nil
}

func dropGun(w *World, e ecs.Entity, _ []float64) {
	hands := w.hands.Get(e)
	if hands == nil || hands.Held().Gun == rules.NoGun || w.gun(hands.Held().Gun).Endless {
		return
	}
	if w.allowed(nil, &w.spent.items, maxItems, "items") {
		held := *hands.Held()
		w.takeAway(hands)
		w.dropItem(w.around(*w.place.Get(e), 100, 160, ItemRadius), Item{Kind: GunItem, Held: held})
	}
}

func say(t *thing, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var text, raw starlark.Value = nil, starlark.MakeInt(3)
	if err := starlark.UnpackArgs(name, args, kwargs, "text", &text, "seconds?", &raw); err != nil {
		return nil, err
	}
	words, _ := textUpTo(mostSaid)(text)
	seconds, err := within(0.5, 15)(raw)
	t.do(func(e ecs.Entity) {
		w := t.world
		if words == "" || !w.allowed(t.ruling, &w.spent.shouts, maxShouts, "things to say") {
			return
		}
		shout := Shout{Thing: t.id, Text: words, Ticks: inTicks(seconds)}
		if p := w.player.Get(e); p != nil {
			shout.Thing, shout.Player = 0, p.seat.ID
		}
		w.shouts = append(w.shouts, shout)
	})
	return starlark.None, err
}

func shootFrom(t *thing, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	gun := "revolver"
	var angle starlark.Value = starlark.None
	if err := starlark.UnpackArgs(name, args, kwargs, "gun?", &gun, "angle?", &angle); err != nil {
		return nil, err
	}
	kind, err := t.world.gunKind(gun)
	if err != nil {
		return nil, err
	}
	turn := math.NaN()
	if angle != starlark.None {
		if turn, err = within(-1e6, 1e6)(angle); err != nil {
			return nil, fmt.Errorf("angle: %w", err)
		}
	}
	t.do(func(e ecs.Entity) {
		w := t.world
		by := Blame{Cause: ByBullet, Gun: kind}
		aim := 0.0
		if p := w.player.Get(e); p != nil {
			by.Player, aim = p.seat.ID, w.hands.Get(e).Aim
		} else if b := w.beast.Get(e); b != nil {
			by, aim = w.blameOf(b), b.Aim
			by.Gun = kind
		}
		if !math.IsNaN(turn) {
			aim = radians(turn)
		}
		w.volley(e, *w.place.Get(e), aim, by)
	})
	return starlark.None, nil
}

func (w *World) gunKind(name string) (rules.GunKind, error) {
	if kind := w.book.Guns[name]; kind != rules.NoGun {
		return kind, nil
	}
	return rules.NoGun, fmt.Errorf("there is no gun %q", name)
}

func followThing(t *thing, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var other starlark.Value
	if err := starlark.UnpackArgs(name, args, kwargs, "other", &other); err != nil {
		return nil, err
	}
	leader, isThing := other.(*thing)
	t.do(func(e ecs.Entity) {
		if z := t.world.zone.Get(e); z != nil {
			z.follow = ecs.Entity{}
			if isThing {
				leader.do(func(to ecs.Entity) {
					if t.world.ecs.Alive(e) {
						t.world.zone.Get(e).follow = to
					}
				})
			}
		}
	})
	return starlark.None, nil
}
