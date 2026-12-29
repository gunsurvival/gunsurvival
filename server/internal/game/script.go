package game

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/mlange-42/ark/ecs"
	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"

	"github.com/gunsurvival/gunsurvival/server/internal/law"
	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

// What the code of a law can do. Everything here is one entry in a table with its
// documentation, so whoever writes laws learns of it from [ScriptReference].

const rulingKey = "ruling"

// The most that all laws together can have in the world, or do in a tick.
const (
	maxCreatures  = 120
	maxItems      = 160
	maxBullets    = 400
	maxExplosions = 6
	maxShouts     = 8
	maxEffects    = 12
	maxZones      = 30
	maxStanding   = 60 // crates
)

type usage struct{ creatures, items, bullets, explosions, shouts, effects, zones, crates int }

func (w *World) usageNow() usage {
	var u usage
	for _, q := range []struct {
		to    *int
		count func() int
	}{
		{&u.creatures, func() int { q := w.beasts.Query(); defer q.Close(); return q.Count() }},
		{&u.items, func() int { q := w.items.Query(); defer q.Close(); return q.Count() }},
		{&u.bullets, func() int { q := w.bullets.Query(); defer q.Close(); return q.Count() }},
		{&u.zones, func() int { q := w.zones.Query(); defer q.Close(); return q.Count() }},
		{&u.crates, func() int { q := w.crates.Query(); defer q.Close(); return q.Count() }},
	} {
		*q.to = q.count()
	}
	return u
}

// allowed counts one more of something, unless there are too many.
func (*World) allowed(r *Ruling, used *int, most int, what string) bool {
	if *used >= most {
		if r != nil {
			r.ignore(what)
		}
		return false
	}
	*used++
	return true
}

type function struct {
	usage string
	doc   string
	call  func(w *World, r *Ruling, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error)
}

// functions are the names that a law finds. They belong to that law.
func (w *World) functions(r *Ruling) starlark.StringDict {
	all := starlark.StringDict{"state": r.state, "map_size": number(w.Map.Size), "pi": number(math.Pi)}
	for name, f := range functions {
		all[name] = starlark.NewBuiltin(name, func(_ *starlark.Thread, _ *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
			if r.Law == nil {
				return nil, fmt.Errorf("%s: only functions such as on_start can use it, because the file itself is read before the law is in force", name)
			}
			return f.call(w, r, name, args, kwargs)
		})
	}
	return all
}

var functions map[string]function

func init() { //nolint:gochecknoinits // the table refers to functions that read it
	functions = map[string]function{
		"players":   {"(alive=True)", "list of all players who are alive, or of all", listPlayers},
		"creatures": {"(name=\"\")", "list of all creatures, or of that kind", listCreatures},
		"crates": {"()", "list of all crates", func(w *World, _ *Ruling, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
			q := w.crates.Query()
			return w.listOf(&q, name, args, kwargs)
		}},
		"items": {"()", "list of everything on the ground that somebody can take", func(w *World, _ *Ruling, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
			q := w.items.Query()
			return w.listOf(&q, name, args, kwargs)
		}},
		"bushes": {"()", "list of all bushes, which hide players. Each has id, x, y and radius, and works wherever a place does. They never move", func(w *World, _ *Ruling, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
			return circles("bush", w.Map.Bushes), starlark.UnpackArgs(name, args, kwargs)
		}},
		"rocks": {"()", "list of all rocks, which stop everybody and bounce bullets. The same as bushes", func(w *World, _ *Ruling, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
			return circles("rock", w.Map.Rocks), starlark.UnpackArgs(name, args, kwargs)
		}},
		nearWord:      {"(where, radius)", "list of living players and creatures around a thing or an (x, y), the nearest first", listNear},
		"spawn":       {"(name, x, y, owner=None)", "a creature. Returns it, so that it can get a look, a target and so on. creatures() and near() know it one tick later", spawnCreature},
		"drop":        {"(thing, x, y)", "lies on the ground until somebody takes it", dropThing},
		crateWord:     {takesPlace, "a crate with loot", putCrate},
		"zone":        {"(x, y, radius=150, color=\"#ff0000\", seconds=5, label=\"\")", "a circle on the ground. It does nothing by itself: on_touch gets who is in it, with other.kind == \"zone\". Returns it", putZone},
		"explode":     {"(x, y, radius=150, damage=60, by=None)", "", explodeAt},
		law.MindShoot: {"(gun, x, y, angle, by=None)", "one shot out of nowhere", shootAt},
		"effect":      {"(name, x, y)", "only to see and hear: " + strings.Join(effectNames(), ", "), showEffect},
		"announce":    {"(text)", "to everybody, large. Once in a while", announce},
		"mischief":    {"(name)", "one of the events of the game, now: " + strings.Join(mischiefNames[1:], ", "), startMischief},
		"change":      {"(world={}, guns={}, creatures={}, looks={}, screen={})", "other settings from now on, on top of those of the file. The next call replaces all of them, so change() takes them back. At most twice per second", changeSettings},
		"after":       {"(seconds, function, *args)", "calls it once, later", later},
		"every":       {"(seconds, function, *args)", "calls it again and again", repeatedly},
		"stop_time": {"(p, seconds=3)", "everything stands still but this player and their creatures: players, creatures, bullets, all in gray. What p shoots meanwhile hangs in the air in front of its target, and flies on when time does. At most 8 seconds, and then not again for 3", func(w *World, _ *Ruling, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
			var who starlark.Value
			var seconds starlark.Value = starlark.MakeInt(3)
			if err := starlark.UnpackArgs(name, args, kwargs, "p", &who, "seconds?", &seconds); err != nil {
				return nil, err
			}
			s, errWho := w.playerOf(who)
			length, errSeconds := within(0, 600)(seconds)
			if err := errors.Join(errWho, errSeconds); err != nil {
				return nil, fmt.Errorf("stop_time: %w", err)
			}
			if w.alive(s) {
				w.later(func() { w.stopTime(s, inTicks(length)) })
			}
			return starlark.None, nil
		}},
		"seconds": {"()", "since the server started", func(w *World, _ *Ruling, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
			return number(float64(w.tick) / rules.TickRate), starlark.UnpackArgs(name, args, kwargs)
		}},
		"free_place": {"()", "(x, y) that is free, and far from the players", func(w *World, _ *Ruling, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
			at := w.freePlace(60)
			return starlark.Tuple{number(at.X), number(at.Y)}, starlark.UnpackArgs(name, args, kwargs)
		}},
		"random": {"()", "between 0 and 1", func(w *World, _ *Ruling, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
			return number(w.rng.Float64()), starlark.UnpackArgs(name, args, kwargs)
		}},
		"randint": {"(low, high)", "a whole number, both included", func(w *World, _ *Ruling, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
			n := numbers{[]string{"low", "high"}, []float64{0, 0}}
			if err := n.read(name, args, kwargs); err != nil {
				return nil, err
			}
			const most = 1 << 30
			low, high := int(math.Round(clamp(n.values[0], most))), int(math.Round(clamp(n.values[1], most)))
			if high < low {
				return nil, errors.New("randint: high must be at least low")
			}
			return starlark.MakeInt(low + w.rng.IntN(high-low+1)), nil
		}},
		"choice": {"(list)", "one of them, None if it is empty", func(w *World, _ *Ruling, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
			var list starlark.Indexable
			if err := starlark.UnpackArgs(name, args, kwargs, "list", &list); err != nil || list.Len() == 0 {
				return starlark.None, err
			}
			return list.Index(w.rng.IntN(list.Len())), nil
		}},
		"sin":   {"(degrees)", "", calculate(func(v float64) float64 { return math.Sin(radians(v)) })},
		"cos":   {"(degrees)", "", calculate(func(v float64) float64 { return math.Cos(radians(v)) })},
		"sqrt":  {"(x)", "", calculate(func(v float64) float64 { return math.Sqrt(max(0, v)) })},
		"floor": {"(x)", "", calculate(math.Floor)},
	}
}

func calculate(f func(float64) float64) func(*World, *Ruling, string, starlark.Tuple, []starlark.Tuple) (starlark.Value, error) {
	return func(_ *World, _ *Ruling, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
		n := numbers{[]string{"x"}, []float64{0}}
		err := n.read(name, args, kwargs)
		return number(f(n.values[0])), err
	}
}

func listPlayers(w *World, _ *Ruling, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	alive := true
	if err := starlark.UnpackArgs(name, args, kwargs, "alive?", &alive); err != nil {
		return nil, err
	}
	var all []starlark.Value
	for _, s := range w.seats {
		if s.entity != (ecs.Entity{}) && (!alive || w.alive(s)) {
			all = append(all, w.thingOf(s.entity))
		}
	}
	return starlark.NewList(all), nil
}

func listCreatures(w *World, _ *Ruling, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var kind string
	if err := starlark.UnpackArgs(name, args, kwargs, "name?", &kind); err != nil {
		return nil, err
	}
	var all []starlark.Value
	for q := w.beasts.Query(); q.Next(); {
		if _, _, b, h := q.Get(); h.Now > 0 && (kind == "" || w.book.Creatures[b.Kind].Name == kind) {
			all = append(all, w.thingOf(q.Entity()))
		}
	}
	return starlark.NewList(all), nil
}

// listOf are the things of a query, which this ends.
func (w *World) listOf(q interface {
	Next() bool
	Entity() ecs.Entity
	Close()
}, name string, args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	if err := starlark.UnpackArgs(name, args, kwargs); err != nil {
		q.Close()
		return nil, err
	}
	var all []starlark.Value
	for q.Next() {
		all = append(all, w.thingOf(q.Entity()))
	}
	return starlark.NewList(all), nil
}

func circles(kind string, of []rules.Circle) starlark.Value {
	all := make([]starlark.Value, 0, len(of))
	for i, c := range of {
		all = append(all, starlarkstruct.FromStringDict(starlark.String(kind), starlark.StringDict{"id": starlark.MakeInt(i), "x": number(c.X), "y": number(c.Y), "radius": number(c.Radius)}))
	}
	return starlark.NewList(all)
}

func listNear(w *World, _ *Ruling, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var where, raw starlark.Value
	if err := starlark.UnpackArgs(name, args, kwargs, "where", &where, "radius", &raw); err != nil {
		return nil, err
	}
	at, err := placeOf(w, where)
	if err != nil {
		return nil, fmt.Errorf("where: %w", err)
	}
	radius, err := within(0, 1e5)(raw)
	if err != nil {
		return nil, fmt.Errorf("radius: %w", err)
	}
	type found struct {
		distance float64
		thing    starlark.Value
	}
	var all []found
	add := func(e ecs.Entity) {
		if d := at.Distance(*w.place.Get(e)); d <= radius {
			all = append(all, found{d, w.thingOf(e)})
		}
	}
	for _, s := range w.seats {
		if w.alive(s) {
			add(s.entity)
		}
	}
	for q := w.beasts.Query(); q.Next(); {
		if _, _, _, h := q.Get(); h.Now > 0 {
			add(q.Entity())
		}
	}
	slices.SortStableFunc(all, func(a, b found) int { return int(math.Copysign(1, a.distance-b.distance)) })
	things := make([]starlark.Value, 0, len(all))
	for _, f := range all {
		if same, err := starlark.Equal(where, f.thing); err == nil && !same {
			things = append(things, f.thing)
		}
	}
	return starlark.NewList(things), nil
}

// onMap reads a place that is on the map.
func (w *World) onMap(x, y starlark.Value) (rules.Place, error) {
	fx, errX := within(-1e6, 1e6)(x)
	fy, errY := within(-1e6, 1e6)(y)
	return rules.Place{X: max(0, min(fx, w.Map.Size)), Y: max(0, min(fy, w.Map.Size))}, errors.Join(errX, errY)
}

func (w *World) newRef(r *Ruling) *thing {
	return &thing{world: w, ruling: r, ref: &ref{id: w.newThing().ID}}
}

// thing is the ID that was promised, or else a new one.
func (r *ref) thing(w *World) *Thing {
	if r == nil {
		return w.newThing()
	}
	return &Thing{r.id}
}

func spawnCreature(w *World, r *Ruling, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var what string
	var x, y, owner starlark.Value
	if err := starlark.UnpackArgs(name, args, kwargs, "name", &what, "x", &x, "y", &y, "owner?", &owner); err != nil {
		return nil, err
	}
	kind := slices.IndexFunc(w.book.Creatures[:], func(c law.Creature) bool { return c.Name == what && what != "" })
	if kind < 0 {
		return nil, fmt.Errorf("spawn: there is no creature %q. Define it in creatures", what)
	}
	if BeastKind(kind) == Pod {
		return nil, errors.New("spawn: pods come with their cluster, use mischief(\"kubectl\")")
	}
	at, err := w.onMap(x, y)
	if err != nil {
		return nil, fmt.Errorf("spawn: %w", err)
	}
	seat, err := w.playerOf(owner)
	if err != nil {
		return nil, fmt.Errorf("owner: %w", err)
	}
	t := w.newRef(r)
	if !w.allowed(r, &w.spent.creatures, maxCreatures, "creatures") {
		t.entity = w.gone
		return t, nil
	}
	lifetime := w.book.Creatures[kind].Lifetime
	if kind < int(beastKinds) && lifetime == 0 {
		lifetime = guestLifetime
	}
	w.spawnBeast(&Beast{Kind: BeastKind(kind), owner: seat, ref: t.ref}, w.within(at, w.stats(BeastKind(kind)).radius), lifetime)
	return t, nil
}

// newGone is an entity that never is. It was one of this world, or it could be mistaken for
// another that is.
func newGone(w *ecs.World) ecs.Entity {
	e := w.NewEntity()
	w.RemoveEntity(e) //nolint:forbidigo // nothing else knows of it yet
	return e
}

func dropThing(w *World, r *Ruling, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var what string
	var x, y starlark.Value
	if err := starlark.UnpackArgs(name, args, kwargs, "thing", &what, "x", &x, "y", &y); err != nil {
		return nil, err
	}
	item, ok := w.itemOf(what)
	if !ok {
		return nil, fmt.Errorf("drop: there is no %q", what)
	}
	at, err := w.onMap(x, y)
	if err == nil && w.allowed(r, &w.spent.items, maxItems, "items") {
		w.dropItem(w.within(at, ItemRadius), item)
	}
	return starlark.None, err
}

func putCrate(w *World, r *Ruling, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var x, y starlark.Value
	if err := starlark.UnpackArgs(name, args, kwargs, "x", &x, "y", &y); err != nil {
		return nil, err
	}
	at, err := w.onMap(x, y)
	if err == nil && w.allowed(r, &w.spent.crates, maxStanding, "crates") {
		w.newCrate(w.within(at, rules.CrateRadius), Crate{})
	}
	return starlark.None, err
}

func putZone(w *World, r *Ruling, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var x, y starlark.Value
	var radius, seconds starlark.Value = starlark.MakeInt(150), starlark.MakeInt(5)
	color, label := "#ff0000", ""
	if err := starlark.UnpackArgs(name, args, kwargs, "x", &x, "y", &y, "radius?", &radius, "color?", &color, "seconds?", &seconds, "label?", &label); err != nil {
		return nil, err
	}
	if !law.IsColor(color) {
		return nil, fmt.Errorf("zone: %q is not a color such as \"#ff8800\"", color)
	}
	at, errAt := w.onMap(x, y)
	size, errRadius := within(20, 2000)(radius)
	lasts, errSeconds := within(0.1, 600)(seconds)
	if err := errors.Join(errAt, errRadius, errSeconds); err != nil {
		return nil, fmt.Errorf("zone: %w", err)
	}
	t := w.newRef(r)
	if !w.allowed(r, &w.spent.zones, maxZones, "zones") {
		t.entity = w.gone
		return t, nil
	}
	w.newZone(t.ref, at, Zone{Radius: size, Color: color, Label: law.CleanText(label, mostLabel), law: r.ID}, inTicks(lasts))
	return t, nil
}

func explodeAt(w *World, r *Ruling, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var x, y, who starlark.Value
	var radius, damage starlark.Value = starlark.MakeInt(150), starlark.MakeInt(60)
	if err := starlark.UnpackArgs(name, args, kwargs, "x", &x, "y", &y, "radius?", &radius, "damage?", &damage, "by?", &who); err != nil {
		return nil, err
	}
	at, errAt := w.onMap(x, y)
	size, errRadius := within(10, 1500)(radius)
	hurts, errDamage := within(0, mostHealth)(damage)
	by, errBy := (&thing{world: w, ruling: r}).blame(who)
	if err := errors.Join(errAt, errRadius, errDamage, errBy); err != nil {
		return nil, fmt.Errorf("explode: %w", err)
	}
	if w.allowed(r, &w.spent.explosions, maxExplosions, "explosions") {
		w.later(func() { w.explode(at, size, int(hurts), by) })
	}
	return starlark.None, nil
}

func shootAt(w *World, r *Ruling, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var gun string
	var x, y, angle, who starlark.Value
	if err := starlark.UnpackArgs(name, args, kwargs, "gun", &gun, "x", &x, "y", &y, "angle", &angle, "by?", &who); err != nil {
		return nil, err
	}
	kind, errGun := w.gunKind(gun)
	at, errAt := w.onMap(x, y)
	turn, errAngle := within(-1e6, 1e6)(angle)
	by, errBy := (&thing{world: w, ruling: r}).blame(who)
	if err := errors.Join(errGun, errAt, errAngle, errBy); err != nil {
		return nil, fmt.Errorf("shoot: %w", err)
	}
	by.Gun = kind
	if by.Player != 0 {
		by.Cause = ByBullet
	}
	w.volley(ecs.Entity{}, at, radians(turn), by)
	return starlark.None, nil
}

var effects = map[string]What{
	"explosion": Explosion, "splat": Splat, "poof": Smoke, "honk": Honk, "squeal": Squeal, "taunt": Taunt, "death": Death,
	"alarm": Paged, "reborn": Rise, "sparkle": Sparkle, crateWord: CrateBroke, "pickup": Pickup, "bite": Bite, "rocket": Incoming,
}

func effectNames() []string { return sorted(effects) }

func showEffect(w *World, r *Ruling, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var what string
	var x, y starlark.Value
	if err := starlark.UnpackArgs(name, args, kwargs, "name", &what, "x", &x, "y", &y); err != nil {
		return nil, err
	}
	kind, ok := effects[what]
	if !ok {
		return nil, fmt.Errorf("effect: there is no %q. There are %s", what, strings.Join(effectNames(), ", "))
	}
	at, err := w.onMap(x, y)
	if err == nil && w.allowed(r, &w.spent.effects, maxEffects, "effects") {
		w.happen(kind, at)
	}
	return starlark.None, err
}

func announce(w *World, r *Ruling, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var text starlark.Value
	if err := starlark.UnpackArgs(name, args, kwargs, "text", &text); err != nil {
		return nil, err
	}
	words, _ := textUpTo(mostSaid)(text)
	const quiet = 3 * rules.TickRate
	if words == "" || r.announced > 0 && w.tick < r.announced+quiet {
		r.ignore("announcements")
		return starlark.None, nil
	}
	r.announced = w.tick
	w.notices = append(w.notices, words)
	return starlark.None, nil
}

var mischiefNames = [...]string{
	NoMischief: "", NpmInstall: "npm_install", StandUp: "clowns", OnCall: "daemons", FridayDeploy: "rockets", Docker: "docker",
	MergeConflict: "swap_places", KubectlApply: "kubectl", DarkMode: "dark", StopTheWorld: "freeze", CookieConsent: "cookies",
}

func startMischief(w *World, r *Ruling, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var what string
	if err := starlark.UnpackArgs(name, args, kwargs, "name", &what); err != nil {
		return nil, err
	}
	kind := slices.Index(mischiefNames[:], what)
	if kind < 1 {
		return nil, fmt.Errorf("mischief: there is no %q. There are %s", what, strings.Join(mischiefNames[1:], ", "))
	}
	const quiet = 5 * rules.TickRate
	if r.mischief > 0 && w.tick < r.mischief+quiet {
		r.ignore("mischief")
		return starlark.None, nil
	}
	r.mischief = w.tick
	w.warnings = append(w.warnings, Warning{Kind: Mischief(kind)})
	w.start(Mischief(kind))
	return starlark.None, nil
}

func changeSettings(w *World, r *Ruling, _ string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	if len(args) > 0 {
		return nil, errors.New("change: name what you change, such as change(world={...})")
	}
	tables := starlark.StringDict{}
	for _, pair := range kwargs {
		key, _ := starlark.AsString(pair[0])
		tables[key] = pair[1]
	}
	patch, err := law.Change(tables, w.book)
	if err != nil {
		return nil, fmt.Errorf("change: %w", err)
	}
	r.patch, w.foldDue = patch, true
	return starlark.None, nil
}

func later(w *World, r *Ruling, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	return starlark.None, w.remind(r, name, args, kwargs, false)
}

func repeatedly(w *World, r *Ruling, name string, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	return starlark.None, w.remind(r, name, args, kwargs, true)
}

func (w *World) remind(r *Ruling, name string, args starlark.Tuple, kwargs []starlark.Tuple, again bool) error {
	if len(args) < 2 || len(kwargs) > 0 {
		return fmt.Errorf("%s: needs the seconds and a function", name)
	}
	seconds, err := within(0, 3600)(args[0])
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	f, ok := args[1].(starlark.Callable)
	if !ok {
		return fmt.Errorf("%s: %s is not a function", name, args[1])
	}
	if len(r.timers) >= maxTimers {
		r.ignore("timers")
		return nil
	}
	wait := uint32(max(1, seconds*rules.TickRate))
	t := timer{at: w.tick + wait, call: f, args: args[2:]}
	if again {
		t.every = max(wait, lawTickEvery)
	}
	r.timers = append(r.timers, t)
	return nil
}

// ScriptReference describes what the code of a law can do, to whoever writes one.
func ScriptReference() string {
	var to strings.Builder
	line := func(name, usage, doc string) {
		fmt.Fprintf(&to, "  %s%s", name, usage)
		if doc != "" {
			fmt.Fprintf(&to, ": %s", doc)
		}
		to.WriteString("\n")
	}
	to.WriteString("Functions that the game calls, if the law has them\n")
	for _, name := range sorted(law.Hooks) {
		if name == botHook {
			line(name, orderDoc(), "")
			continue
		}
		line(name, law.Hooks[name], "")
	}
	to.WriteString("\nFunctions that the code can call\n")
	for _, name := range sorted(functions) {
		line(name, functions[name].usage, functions[name].doc)
	}
	to.WriteString("  print(...): only whoever tests the law reads it, in the report. For numbers that the report does not have\n")
	to.WriteString("  state: a dict that the code may change, to remember things. Other globals are frozen. Things can be keys\n")
	to.WriteString("  map_size, pi, and the usual ones of Starlark: len, range, min, max, abs, int, str, sorted, enumerate, ...\n")
	to.WriteString("\nWhat a thing (player, creature, zone) has. (=) can be set\n")
	for _, name := range sorted(properties) {
		mark := ""
		if properties[name].set != nil {
			mark = " (=)"
		}
		line(name, mark, properties[name].doc)
	}
	to.WriteString("\nWhat can be done to a thing\n")
	for _, name := range sorted(methods) {
		line(name, methods[name].usage, methods[name].doc)
	}
	return to.String()
}

func sorted[T any](m map[string]T) []string {
	names := make([]string, 0, len(m))
	for name := range m {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}
