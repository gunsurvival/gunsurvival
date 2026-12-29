package game

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/mlange-42/ark/ecs"
	"go.starlark.net/starlark"

	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

// A bot plays by the rules of the forest, but nobody told it what a law is about. So a law can say what somebody
// with a brain would do now, in on_bot. What it says are wishes and never keys: how to get there, and how to
// aim, is up to the bot.

const (
	botHook = "on_bot"
	// These also mean something elsewhere.
	fleeWord = "flee"
	nearWord = "near"
	// askEvery is in ticks. Bots are asked about one after the other.
	askEvery = 15
	// mostFled is from how many things one can run at once.
	mostFled = 8
)

// Order is what the laws want a bot to do, in its [View].
type Order struct {
	// Skill and Nerve are 0..1, and 0.5 as long as no law says otherwise.
	Skill, Nerve float64

	Stay     bool
	Go       *rules.Place
	Hunt     *Prey
	Near     float64 // how close it goes to the prey, -1 as it likes
	Flee     []rules.Place
	HoldFire bool
	// Press is a key, "" for none, to be pressed once for each number.
	Press  string
	Number uint32
}

// Prey is whom it goes for. The law says where they are, whether the bot sees them or not.
type Prey struct {
	rules.Place

	Player PlayerID // 0 if it is none
	Thing  uint32
}

// order is what the laws said last. Where things are is found out when somebody looks.
type order struct {
	stay, holdFire bool
	near           float64
	goTo, hunt     *aim
	flee           []*aim
	press          string
	number         uint32
}

// aim is a thing, or a place if that is nil.
type aim struct {
	thing *thing
	at    rules.Place
}

var orderKeys = map[string]string{
	"go":     "a thing or (x, y) to run to, and to stay at",
	"stay":   "True: does not move at all",
	"hunt":   "a player or creature to go for, wherever it is",
	nearWord: "a number: how close it gets to what it hunts. 0 touches it; else it depends on the gun",
	fleeWord: "a thing or (x, y), or a list of them, to keep away from",
	"shoot":  "False: does not shoot",
	"press":  "\"power\", \"taunt\", \"use\" or \"reload\", once",
}

var pressable = []string{"power", "taunt", "use", "reload"}

func orderDoc() string {
	var to strings.Builder
	to.WriteString("(player) about 4 times per second for each living bot: what would a good player do now, who has read the law? Return None to let it play as usual, or a dict with any of these:")
	for _, name := range sorted(orderKeys) {
		fmt.Fprintf(&to, "\n    %q: %s", name, orderKeys[name])
	}
	return to.String()
}

// Guide lets laws tell somebody what to do: whoever is played by a bot.
func (w *World) Guide(id PlayerID) {
	if s := w.seat(id); s != nil {
		s.guided = true
	}
}

// askLaws is a system: it asks what bots should do.
func (w *World) askLaws() {
	hooked := w.hooked(botHook)
	for i, s := range w.seats {
		if !s.guided {
			continue
		}
		if !hooked || !w.alive(s) {
			s.order = nil
			continue
		}
		if (int(w.tick)+4*i)%askEvery != 0 {
			continue
		}
		o := &order{near: -1, number: w.tick}
		for _, r := range slices.Clone(w.rulings) {
			v := w.call(r, botHook, w.thingOf(s.entity))
			if v == nil || v == starlark.None {
				continue
			}
			if err := o.read(w, v); err != nil {
				r.errors = append(r.errors, botHook+": "+err.Error())
			}
		}
		s.order = o
	}
}

// read adds what a law says. The later one has the last word.
func (o *order) read(w *World, v starlark.Value) error {
	d, ok := v.(*starlark.Dict)
	if !ok {
		return fmt.Errorf("must return None or a dict, not %s", v)
	}
	for _, item := range d.Items() {
		key, _ := starlark.AsString(item[0])
		if item[1] == starlark.None {
			continue
		}
		var err error
		switch key {
		case "go":
			o.goTo, err = aimOf(w, item[1])
		case "hunt":
			if o.hunt, err = aimOf(w, item[1]); err == nil && o.hunt.thing == nil {
				o.hunt, err = nil, errors.New("must be a player or a creature")
			}
		case fleeWord:
			o.flee, err = aimsOf(w, item[1])
		case nearWord:
			o.near, err = within(0, 2000)(item[1])
		case "stay":
			o.stay = bool(item[1].Truth())
		case "shoot":
			o.holdFire = !bool(item[1].Truth())
		case "press":
			o.press, _ = starlark.AsString(item[1])
			if !slices.Contains(pressable, o.press) {
				err = fmt.Errorf("%s is not one of %s", item[1], strings.Join(pressable, ", "))
			}
		default:
			err = fmt.Errorf("there is no such wish. There are %s", strings.Join(sorted(orderKeys), ", "))
		}
		if err != nil {
			return fmt.Errorf("%s: %w", item[0], err)
		}
	}
	return nil
}

func aimOf(w *World, v starlark.Value) (*aim, error) {
	if t, ok := v.(*thing); ok {
		return &aim{thing: t}, nil
	}
	at, err := placeOf(w, v)
	return &aim{at: at}, err
}

func aimsOf(w *World, v starlark.Value) ([]*aim, error) {
	if one, err := aimOf(w, v); err == nil {
		return []*aim{one}, nil
	}
	list, ok := v.(starlark.Indexable)
	if !ok {
		return nil, fmt.Errorf("must be a thing, (x, y) or a list of them, not %s", v)
	}
	var all []*aim
	for i := range min(list.Len(), mostFled) {
		one, err := aimOf(w, list.Index(i))
		if err != nil {
			return nil, err
		}
		all = append(all, one)
	}
	return all, nil
}

// place is where it is now. What is dead or gone is nowhere.
func (a *aim) place(w *World) *rules.Place {
	if a == nil {
		return nil
	}
	at := a.at
	if a.thing != nil {
		if !a.thing.here() {
			return nil
		}
		if h := w.health.Get(a.thing.entity); h != nil && h.Now == 0 {
			return nil
		}
		at = *w.place.Get(a.thing.entity)
	}
	return &at
}

// orderOf is nil for everybody who plays themselves.
func (w *World) orderOf(s *Seat) *Order {
	if !s.guided {
		return nil
	}
	to := &Order{Skill: w.book.World.BotSkill, Nerve: w.book.World.BotNerve, Near: -1}
	o := s.order
	if o == nil {
		return to
	}
	to.Stay, to.HoldFire, to.Near, to.Press, to.Number, to.Go = o.stay, o.holdFire, o.near, o.press, o.number, o.goTo.place(w)
	if at := o.hunt.place(w); at != nil && o.hunt.thing.entity != s.entity {
		to.Hunt = &Prey{Place: *at, Thing: o.hunt.thing.id}
		if p := w.player.Get(o.hunt.thing.entity); p != nil {
			to.Hunt.Player = p.seat.ID
		}
	}
	for _, a := range o.flee {
		if at := a.place(w); at != nil && (a.thing == nil || a.thing.entity != s.entity) {
			to.Flee = append(to.Flee, *at)
		}
	}
	return to
}

func isBot(w *World, e ecs.Entity) starlark.Value {
	p := w.player.Get(e)
	return starlark.Bool(p != nil && p.seat.Bot)
}
