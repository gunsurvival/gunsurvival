// Package trial plays a law before anybody has to live with it: a short game between bots,
// once without and once with the law. The report says what went wrong and what became
// different, for whoever wrote the law to judge.
package trial

import (
	"cmp"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/gunsurvival/gunsurvival/server/internal/game"
	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

const (
	seed    = 7
	bots    = 6
	seconds = 60
	// A whole game has to fit into each tick, for all players, next to other rooms.
	slowTick = 6 * time.Millisecond
)

// Case is what to try.
type Case struct {
	// Laws that are in force already, oldest first.
	Laws []string `json:"laws"`
	Law  string   `json:"law"`
	// Players are those who play now: bots take their names, because a law may be about them.
	Players []string `json:"players"`
}

// Report is what came out. A law with problems must not come into force.
type Report struct {
	Problems []string `json:"problems"`
	Notes    []string `json:"notes"`
}

func (c *Case) names() []string {
	names := slices.Clone(c.Players)
	for i := len(names); i < bots; i++ {
		names = append(names, fmt.Sprintf("bot %d", i+1))
	}
	return names[:bots]
}

// OK tells whether the law can come into force.
func (r *Report) OK() bool { return len(r.Problems) == 0 }

func (r *Report) String() string {
	var to strings.Builder
	if r.OK() {
		to.WriteString("PASSED\n")
	} else {
		to.WriteString("FAILED\n")
	}
	for _, p := range r.Problems {
		fmt.Fprintf(&to, "problem: %s\n", p)
	}
	for _, n := range r.Notes {
		fmt.Fprintf(&to, "%s\n", n)
	}
	return to.String()
}

// outcome is what a game was like.
type outcome struct {
	deaths    int
	byLaw     int
	alive     float64 // share of the time
	walked    float64 // units per second, while alive
	bullets   int
	creatures int // the most at once
	items     int
	tick      time.Duration // on average
	slowest   time.Duration
	said      []string
	status    []string
}

// Run plays both games.
func Run(c Case) *Report {
	r := &Report{}
	names := c.names()
	before := play(game.NewWorld(seed), names, c.Laws, nil)
	w := game.NewWorld(seed)
	var law *game.Ruling
	after := play(w, names, c.Laws, func() error {
		var err error
		law, err = w.Enact(c.Law, "trial", 1, 0)
		return err //nolint:wrapcheck // it is for the author of the law, as it is
	})
	if law == nil {
		r.Problems = append(r.Problems, after.said...)
		return r
	}
	r.judge(law, before, after)
	r.compare(law, before, after)
	return r
}

func (r *Report) judge(law *game.Ruling, before, after *outcome) {
	problem := func(format string, about ...any) { r.Problems = append(r.Problems, fmt.Sprintf(format, about...)) }
	errors := slices.Compact(slices.Clone(law.Errors()))
	for _, e := range errors[:min(3, len(errors))] {
		problem("the code failed:\n%s", e)
	}
	if after.tick > slowTick {
		problem("too slow: %v per tick, at most %v. Do less in on_tick, or have fewer creatures", after.tick.Round(time.Microsecond), slowTick)
	}
	const leastAlive = 0.4
	if after.alive < leastAlive && after.alive < before.alive*0.7 {
		problem("players are dead %.0f%% of the time. That is no fun: they need a chance", 100*(1-after.alive))
	}
	const leastWalk = 0.12
	if after.walked < before.walked*leastWalk {
		problem("players hardly get anywhere: %.0f units per second instead of %.0f", after.walked, before.walked)
	}
}

func (r *Report) compare(law *game.Ruling, before, after *outcome) {
	note := func(format string, about ...any) { r.Notes = append(r.Notes, fmt.Sprintf(format, about...)) }
	note("%d bots played for %d seconds without the law -> with it:", bots, seconds)
	note("  deaths %d -> %d (%d of them by the law itself)", before.deaths, after.deaths, after.byLaw)
	note("  alive %.0f%% -> %.0f%% of the time, walked %.0f -> %.0f units per second", 100*before.alive, 100*after.alive, before.walked, after.walked)
	note("  bullets %d -> %d, most creatures at once %d -> %d, most items %d -> %d", before.bullets, after.bullets, before.creatures, after.creatures, before.items, after.items)
	var silent []string
	for _, name := range slices.Sorted(maps.Keys(law.Hooks)) {
		if n := law.Calls()[name]; n > 0 {
			note("  %s was called %d times", name, n)
		} else {
			silent = append(silent, name)
		}
	}
	if len(silent) > 0 {
		note("  never called in this game: %s", strings.Join(silent, ", "))
	}
	for _, what := range slices.Sorted(maps.Keys(law.Ignored())) {
		note("  over the limit and ignored: %d %s", law.Ignored()[what], what)
	}
	for _, line := range law.Printed() {
		note("  printed: %s", line)
	}
	if n := len(after.status); n > 0 {
		note("  status changed %d times, such as: %s", n, strings.Join(after.status[n-min(n, 3):], " | "))
	}
	if len(after.said) > 0 {
		note("  it said: %s", strings.Join(after.said, " | "))
	}
}

// play lets bots play, with a law that comes after a few seconds.
func play(w *game.World, names, laws []string, enact func() error) *outcome {
	o := &outcome{}
	for _, source := range laws {
		_, _ = w.Enact(source, "", 0, 0) // it may only fail in a real game
	}
	for i, name := range names[:bots-1] {
		w.Join(game.PlayerID(i + 1))
		w.Play(game.PlayerID(i+1), name)
	}
	const (
		warmUp    = 3 * rules.TickRate
		lateTick  = 6 * rules.TickRate
		deathTick = 30 * rules.TickRate
	)
	last := map[game.PlayerID]rules.Place{}
	living := 0
	seen := map[uint32]bool{}
	for tick := range seconds * rules.TickRate {
		if tick == warmUp && enact != nil {
			if err := enact(); err != nil {
				o.said = []string{err.Error()}
				return o
			}
		}
		switch tick {
		case lateTick: // for what a law does to somebody new
			w.Join(bots)
			w.Play(bots, names[bots-1])
		case deathTick: // and to the dead
			for id := game.PlayerID(1); id <= bots; id++ {
				w.Kill(id)
			}
		default:
		}
		began := time.Now()
		var spent time.Duration
		for id := game.PlayerID(1); id <= bots; id++ {
			spent += time.Since(began)
			v := w.See(id)
			in := decide(v, tick, int(id))
			began = time.Now()
			w.Apply(id, in, 0)
			if v.Self != nil && v.Self.Health > 0 {
				living++
				if d := v.Self.Distance(last[id]); d < 100 {
					o.walked += d
				}
				last[id] = v.Self.Place
			}
			o.creatures, o.items = max(o.creatures, len(v.Beasts)), max(o.items, len(v.Items))
			for _, b := range v.Bullets {
				seen[b.ID] = true
			}
		}
		w.Step()
		spent += time.Since(began)
		o.tick += spent
		o.slowest = max(o.slowest, spent)
		news, _ := w.TakeNews()
		for _, n := range news {
			o.deaths++
			if n.By.Cause == game.ByLaw || n.By.Cause == game.ByCreature {
				o.byLaw++
			}
		}
		for _, s := range w.TakeStatuses() {
			o.status = append(o.status, s.Text)
		}
		shouts, notices := w.TakeTalk()
		for _, s := range shouts {
			notices = append(notices, s.Text)
		}
		for _, text := range notices {
			if len(o.said) < 8 && !slices.Contains(o.said, text) {
				o.said = append(o.said, text)
			}
		}
	}
	const ticks = seconds * rules.TickRate
	o.bullets = len(seen)
	o.tick /= ticks
	o.alive = float64(living) / (bots * ticks)
	o.walked /= max(1, float64(living)/rules.TickRate)
	return o
}

// decide is a bot: it walks about, goes for whoever is near, and tries every key.
func decide(v *game.View, tick, id int) game.Input {
	in := game.Input{Use: tick%31 == id, Power: tick%97 == id, Taunt: tick%401 == id}
	if v.Self == nil {
		return in
	}
	me := v.Self.Place
	heading := float64(id) + 0.7*math.Floor(float64(tick)/90)*float64(1+id%3)
	in.MoveX, in.MoveY = math.Cos(heading), math.Sin(heading)
	in.Aim = heading
	var targets []rules.Place
	for i := range v.Players {
		targets = append(targets, v.Players[i].Place)
	}
	for i := range v.Beasts {
		targets = append(targets, v.Beasts[i].Place)
	}
	if len(targets) == 0 {
		// Towards the others, who are around the middle.
		const middle, some = 2000, 0.3
		in.MoveX, in.MoveY = some*in.MoveX+(middle-me.X)/middle, some*in.MoveY+(middle-me.Y)/middle
		return in
	}
	at := slices.MinFunc(targets, func(a, b rules.Place) int { return cmp.Compare(me.Distance(a), me.Distance(b)) })
	const sloppy = 0.12
	in.Aim = math.Atan2(at.Y-me.Y, at.X-me.X) + sloppy*math.Sin(float64(tick*(id+1)))
	in.Shoot = me.Distance(at) < 650 && (tick/40+id)%3 != 0
	return in
}
