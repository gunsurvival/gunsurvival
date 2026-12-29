package game

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"

	"github.com/mlange-42/ark/ecs"
	"go.starlark.net/starlark"

	"github.com/gunsurvival/gunsurvival/server/internal/law"
	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

// Laws that players came up with. What they may set is in package law, and what their code
// can do in script.go. This file enacts and repeals them, and calls their code.
//
// A law is a guest: it can do nearly anything, but not too often, and one that keeps
// failing is thrown out. Going over a limit does nothing and is counted, it is not an error.

const (
	// MaxLaws are in force at once. One more, and the oldest is garbage.
	MaxLaws = 3
	// lawLasts is how long. Then the game is as before, and there is room for a new idea.
	lawLasts = 20 * 60 * rules.TickRate

	callSteps    = 40_000  // of one call into a law
	tickSteps    = 120_000 // of all calls into one law in a tick
	maxDepth     = 3       // of laws that react to what laws did
	maxErrors    = 3       // until a law is thrown out
	maxTimers    = 60
	maxState     = 4000 // values that a law remembers
	lawTickEvery = 6    // ticks between two on_tick
	// changeEvery is how often a law may change its settings, because everybody has to be told.
	changeEvery = rules.TickRate / 2
)

type legislation struct {
	base, book *law.Book
	names      law.Names
	rulings    []*Ruling // oldest first
	lastRuling uint32
	depth      int
	calling    uint32 // the law whose code runs
	spent      usage

	// heldBack are the guns that a law kept from shooting, so clients cannot know when they do.
	heldBack     [rules.MaxGuns]bool
	rulesChanged bool
	foldDue      bool
	lastFold     uint32
	broken       []Broken
	shouts       []Shout
	notices      []string
	words        words
	regen        float64 // health that is due
}

// Ruling is a law in force.
type Ruling struct {
	*law.Law

	ID     uint32
	Author string
	// AuthorID may have left by now.
	AuthorID PlayerID
	// ends is the tick after which it is over.
	ends uint32

	patch  *law.Law // what its code changed since
	state  *starlark.Dict
	timers []timer
	steps  uint64 // in this tick
	errors []string
	calls  map[string]int
	// The ticks of the last ones.
	announced, mischief uint32
	// printed is for who tests it.
	printed []string
	// ignored counts what it wanted beyond the limits, by what it was.
	ignored map[string]int
}

// Errors are the failures of its code so far.
func (r *Ruling) Errors() []string { return r.errors }

// Printed is what its code wrote for whoever tests it.
func (r *Ruling) Printed() []string { return r.printed }

func (r *Ruling) print(_ *starlark.Thread, text string) {
	const most, longest = 40, 300
	if len(r.printed) < most {
		r.printed = append(r.printed, law.CleanText(text, longest))
	}
}

// Ignored counts what it wanted beyond the limits.
func (r *Ruling) Ignored() map[string]int { return r.ignored }

// Calls counts how often the game called each of its functions.
func (r *Ruling) Calls() map[string]int { return r.calls }

type timer struct {
	at, every uint32
	call      starlark.Callable
	args      starlark.Tuple
}

// Broken is a law that was thrown out because its code fails.
type Broken struct {
	Ruling *Ruling
	Reason string
}

// Shout is something that a player or a creature says.
type Shout struct {
	Thing  uint32 // 0 if a player does
	Player PlayerID
	Text   string
	Ticks  int
}

// BaseBook is the game without any law.
func BaseBook() *law.Book {
	b := &law.Book{
		Tuning: rules.NewTuning(),
		World: law.World{
			MaxHealth: rules.MaxHealth, Respawn: respawnTicks, Protection: protectTicks, Damage: 1, Healing: medkitHeals,
			Crates: crates, Languages: languages, Mischief: true, Hiding: true, Looting: true, BotSkill: 0.5, BotNerve: 0.5, Loot: maps.Clone(crateLoot),
			Gun: law.GunNames[rules.Revolver],
		},
		Guns:   map[string]rules.GunKind{},
		Looks:  map[string]string{},
		Screen: law.Screen{Zoom: 1, Filter: law.Filters[0]},
	}
	for kind := rules.GunKind(1); kind < rules.FirstNewGun; kind++ {
		b.Guns[law.GunNames[kind]] = kind
	}
	for kind := range beastKinds {
		s := statsOf(kind)
		b.Creatures[kind] = law.Creature{
			Name: s.name, Radius: s.radius, Health: s.health, Speed: s.speed, Sight: s.sight, Damage: s.damage, Every: s.every, Count: -1,
		}
	}
	return b
}

// Book is the game as it is now.
func (w *World) Book() *law.Book { return w.book }

func (w *World) Rulings() []*Ruling { return w.rulings }

// HeldBack tells whether only the server knows if a gun shoots.
func (w *World) HeldBack(gun rules.GunKind) bool { return w.heldBack[gun] }

// TakeRulesChanged tells whether the book is another one since the last call.
func (w *World) TakeRulesChanged() bool {
	changed := w.rulesChanged
	w.rulesChanged = false
	return changed
}

func (w *World) TakeBroken() []Broken {
	broken := w.broken
	w.broken = nil
	return broken
}

// TakeTalk returns what laws let somebody say, and what they announced.
func (w *World) TakeTalk() (shouts []Shout, notices []string) {
	shouts, notices = w.shouts, w.notices
	w.shouts, w.notices = nil, nil
	return shouts, notices
}

// Enact puts a law in force, on top of those that are.
//
// @param instead the ID of a law that makes room for it, or 0.
func (w *World) Enact(source, author string, id PlayerID, instead uint32) (*Ruling, error) {
	r := &Ruling{Author: author, AuthorID: id, state: new(starlark.Dict), ignored: map[string]int{}, calls: map[string]int{}}
	l, err := law.Parse(source, w.functions(r), w.base)
	if err != nil {
		return nil, fmt.Errorf("the law is not valid:\n%w", err)
	}
	r.Law = l
	w.repeal(instead)
	for len(w.rulings) >= MaxLaws {
		oldest := w.rulings[0]
		w.repeal(oldest.ID)
		w.buryLaw(oldest)
	}
	w.lastRuling++
	r.ID = w.lastRuling
	r.ends = w.tick + lawLasts
	w.rulings = append(w.rulings, r)
	w.fold()
	w.call(r, "on_start")
	w.flush()
	return r, nil
}

// Kill is for trials, where every law should get to see a death.
func (w *World) Kill(id PlayerID) {
	if s := w.seat(id); w.alive(s) {
		w.health.Get(s.entity).Now = 0
		w.die(s.entity, Blame{Cause: BySky})
		w.flush()
	}
}

// SecondsLeft is how much longer a law is in force.
func (w *World) SecondsLeft(r *Ruling) uint32 { return (r.ends - w.tick) / rules.TickRate }

// repeal takes a law back, with everything that it left behind.
func (w *World) repeal(id uint32) {
	i := slices.IndexFunc(w.rulings, func(r *Ruling) bool { return r.ID == id })
	if i < 0 {
		return
	}
	w.rulings = slices.Delete(w.rulings, i, i+1)
	for q := w.zones.Query(); q.Next(); {
		if _, _, z := q.Get(); z.law == id {
			w.remove(q.Entity())
		}
	}
	for q := w.customs.Query(); q.Next(); {
		if c := q.Get(); c.law == id {
			*c = *newCustom()
			w.resetHealthAndMind(q.Entity())
			w.refresh(q.Entity())
		}
	}
	w.startTime()
	for _, s := range w.seats {
		if s.entity != (ecs.Entity{}) {
			p := w.player.Get(s.entity)
			p.safe, p.invisible, p.frozen = min(p.safe, 1), min(p.invisible, 1), min(p.frozen, 1)
		}
	}
	w.fold()
	w.flush()
}

// resetHealthAndMind is for when the law is gone that changed them.
func (w *World) resetHealthAndMind(e ecs.Entity) {
	b := w.beast.Get(e)
	if b == nil {
		scale(w.health.Get(e), w.book.World.MaxHealth)
		return
	}
	stats := w.stats(b.Kind)
	b.mind, w.mind.Get(e).Think = "", stats.think
	scale(w.health.Get(e), stats.health)
}

// fold makes the book from all laws, and the world like the book. What a law did to a
// single player or creature stays, as long as the book says the same about them.
func (w *World) fold() {
	before := w.book
	var laws []*law.Law
	for _, r := range w.rulings {
		laws = append(laws, r.Law)
		if r.patch != nil {
			laws = append(laws, r.patch)
		}
	}
	w.book = law.Fold(w.base, laws, &w.names)
	w.rulesChanged, w.foldDue, w.lastFold = true, false, w.tick
	w.heldBack = [rules.MaxGuns]bool{}
	w.Map.Tune(&w.book.Tuning)

	for _, s := range w.seats {
		if s.entity == (ecs.Entity{}) {
			continue
		}
		if w.book.World.MaxHealth != before.World.MaxHealth {
			scale(w.health.Get(s.entity), w.book.World.MaxHealth)
		}
		w.checkHands(w.hands.Get(s.entity), before.World.Gun)
		w.refresh(s.entity)
	}
	for q := w.items.Query(); q.Next(); {
		if _, _, item := q.Get(); item.Kind == GunItem && w.gun(item.Held.Gun).Pellets == 0 {
			w.remove(q.Entity())
		}
	}
	var living [law.MaxCreatures]int
	for q := w.beasts.Query(); q.Next(); {
		_, _, b, health := q.Get()
		c := &w.book.Creatures[b.Kind]
		living[b.Kind]++
		if c.Name == "" || c.Count >= 0 && living[b.Kind] > c.Count && c.Count != before.Creatures[b.Kind].Count ||
			w.book.World.Languages == 0 && b.Kind >= Gopher && b.Kind <= Elephant {
			w.remove(q.Entity())
			continue
		}
		if c.Health != before.Creatures[b.Kind].Health {
			scale(health, w.stats(b.Kind).health)
		}
		if b.mind == "" {
			w.mind.Get(q.Entity()).Think = w.stats(b.Kind).think
		}
		w.refresh(q.Entity())
	}
	standing := 0
	for q := w.crates.Query(); q.Next(); {
		standing++
		if standing > w.book.World.Crates && w.book.World.Crates < before.World.Crates {
			w.remove(q.Entity())
		}
	}
}

func scale(health *Health, most int) {
	if most == health.Max {
		return
	}
	if health.Now > 0 {
		health.Now = max(1, min(most, health.Now*most/max(1, health.Max)))
	}
	health.Max = most
}

// checkHands takes guns away that are no more, and trades the one that everybody starts with.
func (w *World) checkHands(hands *rules.Hands, startedWith string) {
	first := w.firstGun()
	for i := range hands.Slots {
		held := &hands.Slots[i]
		if startedWith != w.book.World.Gun && held.Gun == w.book.Guns[startedWith] || held.Gun != rules.NoGun && w.gun(held.Gun).Pellets == 0 {
			*held = rules.Held{}
			if i == hands.Slot || hands.Slots[1-i].Gun == rules.NoGun {
				*held = first
			}
			hands.Reloading = false
		}
		held.Loaded = min(held.Loaded, w.gun(held.Gun).Magazine)
	}
}

// firstGun is what nobody is ever left without, unless a law says so.
func (w *World) firstGun() rules.Held {
	kind := w.book.Guns[w.book.World.Gun]
	stats := w.gun(kind)
	held := rules.Held{Gun: kind, Loaded: stats.Magazine}
	if !stats.Endless {
		held.Spare = min(2*stats.Magazine, 255)
	}
	return held
}

func (w *World) newHands() rules.Hands {
	hands := rules.NewHands()
	hands.Slots[0] = w.firstGun()
	return hands
}

// takeAway removes the gun in use.
func (w *World) takeAway(hands *rules.Hands) {
	hands.TakeAway()
	if hands.Held().Gun == rules.NoGun {
		*hands.Held() = w.firstGun()
	}
}

func (w *World) gun(kind rules.GunKind) *rules.GunStats { return w.book.Gun(kind) }

func (w *World) gunName(kind rules.GunKind) string {
	if kind < 0 || kind >= rules.MaxGuns {
		return ""
	}
	if kind < rules.FirstNewGun {
		return law.GunNames[kind]
	}
	return w.book.GunLooks[kind].Name
}

// friends are two different players in one team.
func (w *World) friends(a, b *Seat) bool {
	if a == nil || b == nil || a == b || a.entity == (ecs.Entity{}) || b.entity == (ecs.Entity{}) {
		return false
	}
	team := w.custom.Get(a.entity).Team
	return team != 0 && team == w.custom.Get(b.entity).Team
}

// runLaws is a system: it calls what laws do all by themselves.
func (w *World) runLaws() {
	w.spent = w.usageNow()
	w.heal()
	for _, r := range slices.Clone(w.rulings) {
		r.steps = 0
		w.runTimers(r)
	}
	if w.tick%lawTickEvery == 0 {
		w.hook("on_tick")
		w.touchLaws()
	}
	if w.foldDue && w.tick >= w.lastFold+changeEvery {
		w.fold()
	}
	for _, r := range slices.Clone(w.rulings) {
		if w.tick%rules.TickRate == 0 && size(r.state, maxState) > maxState {
			r.errors = append(r.errors, fmt.Sprintf("state: holds more than %d values", maxState))
			r.errors = append(r.errors, r.errors...)
		}
		if w.tick >= r.ends {
			w.repeal(r.ID)
			w.buryLaw(r)
			continue
		}
		if len(r.errors) >= maxErrors {
			w.broken = append(w.broken, Broken{r, r.errors[len(r.errors)-1]})
			w.repeal(r.ID)
		}
	}
}

func (w *World) heal() {
	w.regen += w.book.World.Regen / rules.TickRate
	due := int(math.Trunc(w.regen))
	if due == 0 {
		return
	}
	w.regen -= float64(due)
	for _, s := range w.seats {
		if w.alive(s) {
			health := w.health.Get(s.entity)
			if due < 0 && health.Now <= 1 {
				continue
			}
			health.Now = max(1, min(health.Max, health.Now+due))
		}
	}
}

func (w *World) runTimers(r *Ruling) {
	var due []timer
	r.timers = slices.DeleteFunc(r.timers, func(t timer) bool {
		if t.at > w.tick {
			return false
		}
		due = append(due, t)
		return true
	})
	for _, t := range due {
		w.run(r, t.call, t.args)
		if t.every > 0 {
			t.at = w.tick + t.every
			r.timers = append(r.timers, t)
		}
	}
}

// touchLaws calls on_touch for everybody who touches somebody.
func (w *World) touchLaws() {
	if !w.hooked("on_touch") {
		return
	}
	type contact struct{ player, other ecs.Entity }
	var contacts []contact
	meets := func(e ecs.Entity, at rules.Place, radius float64) {
		for _, s := range w.seats {
			if w.alive(s) && s.entity != e && w.place.Get(s.entity).Distance(at) < radius+w.body.Get(s.entity).Radius+touchReach {
				contacts = append(contacts, contact{s.entity, e})
			}
		}
	}
	for _, s := range w.seats {
		if w.alive(s) {
			meets(s.entity, *w.place.Get(s.entity), w.body.Get(s.entity).Radius)
		}
	}
	for q := w.beasts.Query(); q.Next(); {
		_, at, _, _ := q.Get()
		meets(q.Entity(), *at, w.body.Get(q.Entity()).Radius)
	}
	for q := w.zones.Query(); q.Next(); {
		_, at, z := q.Get()
		meets(q.Entity(), *at, z.Radius-rules.PlayerRadius-touchReach) // the middle has to be in it
	}
	for _, c := range contacts {
		w.hook("on_touch", w.thingOf(c.player), w.thingOf(c.other))
	}
}

const touchReach = 6

// followZones is a system.
func (w *World) followZones() {
	for q := w.zones.Query(); q.Next(); {
		if _, at, z := q.Get(); z.follow != (ecs.Entity{}) && w.ecs.Alive(z.follow) {
			*at = *w.place.Get(z.follow)
		}
	}
}

func (w *World) hooked(name string) bool {
	return slices.ContainsFunc(w.rulings, func(r *Ruling) bool { return r.Hooks[name] != nil })
}

// hook calls that function in every law, and returns the last answer that is not None.
func (w *World) hook(name string, args ...starlark.Value) starlark.Value {
	var answer starlark.Value
	if len(w.rulings) == 0 || !w.hooked(name) {
		return nil
	}
	for _, r := range slices.Clone(w.rulings) {
		if v := w.call(r, name, args...); v != nil && v != starlark.None {
			answer = v
		}
	}
	return answer
}

// judge lets laws change how much something hurts.
func (w *World) judge(name string, target ecs.Entity, damage int, by Blame) int {
	if !w.hooked(name) {
		return damage
	}
	attacker := w.playerThing(by.Player)
	for _, r := range slices.Clone(w.rulings) {
		v := w.call(r, name, w.thingOf(target), attacker, starlark.MakeInt(damage), starlark.String(w.gunName(by.Gun)), starlark.String(by.cause()))
		if f, ok := starlark.AsFloat(v); ok && finite(f) {
			damage = int(math.Round(max(-mostHealth, min(f, mostHealth))))
		}
	}
	return damage
}

const mostHealth = 100_000

func (w *World) call(r *Ruling, name string, args ...starlark.Value) starlark.Value {
	f := r.Hooks[name]
	if f == nil {
		return nil
	}
	r.calls[name]++
	if !f.HasVarargs() {
		args = args[:min(len(args), f.NumParams())]
	}
	return w.run(r, f, args)
}

func (w *World) run(r *Ruling, f starlark.Callable, args starlark.Tuple) starlark.Value {
	if len(r.errors) >= maxErrors || w.depth >= maxDepth {
		return nil
	}
	if r.steps >= tickSteps {
		r.ignore("calls, because the law was too slow in that tick")
		return nil
	}
	w.depth++
	before := w.calling
	w.calling = r.ID
	defer func() { w.depth, w.calling = w.depth-1, before }()
	thread := &starlark.Thread{Name: r.Name, Print: r.print}
	thread.SetLocal(rulingKey, r)
	thread.SetMaxExecutionSteps(callSteps)
	v, err := starlark.Call(thread, f, args, nil)
	r.steps += thread.ExecutionSteps()
	if err != nil {
		r.errors = append(r.errors, explain(err))
		return nil
	}
	return v
}

func explain(err error) string {
	if e, ok := errors.AsType[*starlark.EvalError](err); ok {
		return e.Backtrace()
	}
	return err.Error()
}

func (r *Ruling) ignore(what string) { r.ignored[what]++ }

// size counts the values in v, but not much further than most.
func size(v starlark.Value, most int) int {
	n := 1
	switch v := v.(type) {
	case starlark.String:
		return 1 + len(v)/64
	case *starlark.Dict:
		for _, item := range v.Items() {
			if n += size(item[0], most-n) + size(item[1], most-n); n > most {
				break
			}
		}
	case starlark.Iterable:
		if s, ok := v.(starlark.Sequence); ok && s.Len() > most {
			return s.Len()
		}
		for item := range starlark.Elements(v) {
			if n += size(item, most-n); n > most {
				break
			}
		}
	default:
	}
	return n
}
