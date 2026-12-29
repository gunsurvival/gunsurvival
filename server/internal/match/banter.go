package match

import (
	"cmp"
	"context"
	"maps"
	"math"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/gunsurvival/gunsurvival/server/internal/banter"
	"github.com/gunsurvival/gunsurvival/server/internal/bots"
	"github.com/gunsurvival/gunsurvival/server/internal/game"
	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

const (
	linesKept = 8
	// Somebody reads first. More lines by then are answered together.
	readTicks = rules.TickRate / 2
	// answersEvery is how often they answer at most: each may cost money.
	answersEvery = 4 * rules.TickRate
	// remarksEvery is how often they say something about a death without being asked.
	remarksEvery = 45 * rules.TickRate
	remarkChance = 0.35
	perKey       = 4 // ticks
	longestTyped = 4 * rules.TickRate
	feelsFor     = 90 * rules.TickRate
)

// parlor is the talk between bots and players.
type parlor struct {
	talker banter.Talker // nil if bots are silent
	memory *banter.Memory
	lines  []banter.Line
	// asked is the player who waits for an answer since a tick, 0 for nobody.
	asked   game.PlayerID
	since   int
	busy    bool
	next    int // the first tick for another answer
	remarks int
	typed   []typed
	// vows are what bots say once they got somebody.
	vows map[vow]string
}

type vow struct{ bot, player game.PlayerID }

// typed is a line that will be there when it is written.
type typed struct {
	at   int
	by   game.PlayerID
	text string
}

func (p *parlor) remember(who, text string, bot bool) {
	p.lines = append(p.lines, banter.Line{Who: who, Text: text, Bot: bot})
	p.lines = p.lines[max(0, len(p.lines)-linesKept):]
}

// overhear is for what a player said.
func (m *match) overhear(id game.PlayerID, text string) {
	p := &m.parlor
	p.remember(m.world.NameOf(id), text, false)
	if p.asked == 0 {
		p.since = m.tick
	}
	p.asked = id
}

// forget is for who left.
func (m *match) forget(id game.PlayerID) {
	delete(m.voices, id)
	maps.DeleteFunc(m.parlor.vows, func(v vow, _ string) bool { return v.bot == id || v.player == id })
	if m.parlor.asked == id {
		m.parlor.asked = 0
	}
}

// recall gives a bot the feelings back that it had about those who are here.
func (m *match) recall(w *worker) {
	for _, s := range m.world.Seats() {
		if !s.Bot && s.Name != "" {
			known := m.parlor.memory.Of(w.name, s.Name)
			w.feel(s.ID, known.Feels)
		}
	}
}

// recognize is for a player who begins to play.
func (m *match) recognize(id game.PlayerID) {
	name := m.world.NameOf(id)
	var best *worker
	most := 0
	for _, w := range m.crew.bots {
		known := m.parlor.memory.Of(w.name, name)
		w.feel(id, known.Feels)
		if n := len(known.Notes); n > most {
			best, most = w, n
		}
	}
	if p := &m.parlor; best != nil && !p.busy && p.asked == 0 && m.tick >= p.next {
		m.ask(id, banter.Back(name), best)
	}
}

func (w *worker) feel(about game.PlayerID, d banter.Deed) {
	switch d {
	case banter.Hunt:
		w.head.Feel(about, bots.Hate, feelsFor)
	case banter.Befriend:
		w.head.Feel(about, bots.Love, feelsFor)
	case banter.Avoid:
		w.head.Feel(about, bots.Fear, feelsFor)
	case banter.Forgive:
		w.head.Feel(about, bots.Nothing, 0)
	case banter.Nothing:
	default:
	}
}

// gossip lets bots write and answer.
func (m *match) gossip() {
	p := &m.parlor
	p.typed = slices.DeleteFunc(p.typed, func(t typed) bool {
		if t.at > m.tick {
			return false
		}
		if m.say(t.by, t.text) {
			p.remember(m.world.NameOf(t.by), t.text, true)
		}
		return true
	})
	if p.asked != 0 && !p.busy && m.tick >= max(p.since+readTicks, p.next) {
		about := p.asked
		p.asked = 0
		m.ask(about, "", m.addressed(about))
	}
}

// witness lets bots feel and talk about a death.
func (m *match) witness(n game.News) {
	victim, killer := m.worker(n.Victim), m.worker(n.By.Player)
	if victim != nil && killer == nil && m.world.NameOf(n.By.Player) != "" {
		m.parlor.memory.Fought(victim.name, m.world.NameOf(n.By.Player), false)
	} else if killer != nil && victim == nil {
		m.parlor.memory.Fought(killer.name, m.world.NameOf(n.Victim), true)
	}
	if n.Victim == n.By.Player || n.By.Player == 0 {
		return
	}
	if victim != nil {
		victim.head.Died(n.By.Player)
	}
	if killer != nil {
		killer.head.Killed(n.Victim)
		v := vow{killer.id, n.Victim}
		if text := m.parlor.vows[v]; text != "" {
			delete(m.parlor.vows, v)
			m.write(killer, text)
			return
		}
	}
	p := &m.parlor
	if (victim == nil) == (killer == nil) || p.busy || p.asked != 0 || m.tick < p.remarks || m.rng.Float64() > remarkChance {
		return
	}
	p.remarks = m.tick + remarksEvery
	if killer != nil {
		m.ask(n.Victim, banter.Killed(killer.name, m.world.NameOf(n.Victim)), killer)
	} else {
		m.ask(n.By.Player, banter.Died(victim.name, m.world.NameOf(n.By.Player)), victim)
	}
}

// ask lets the talker think, while the game goes on.
func (m *match) ask(about game.PlayerID, event string, near *worker) {
	p := &m.parlor
	if p.talker == nil || near == nil {
		return
	}
	s := banter.Scene{Lines: slices.Clone(p.lines), Event: event, To: m.world.NameOf(about), Near: near.name}
	for _, w := range m.crew.bots {
		b := banter.Someone{Name: w.name, Feels: m.feelings(w)}
		for _, seat := range m.world.Seats() {
			if !seat.Bot && seat.Name != "" {
				b.Knows = append(b.Knows, m.parlor.memory.Of(w.name, seat.Name))
			}
		}
		s.Bots = append(s.Bots, b)
	}
	for _, seat := range m.world.Seats() {
		if !seat.Bot && seat.Name != "" {
			s.Players = append(s.Players, seat.Name)
		}
	}
	for _, r := range m.world.Rulings() {
		s.Laws = append(s.Laws, r.Law.Name+": "+r.Text)
	}
	p.busy, p.next = true, m.tick+answersEvery
	go func() {
		r := p.talker.Answer(context.Background(), &s)
		m.host.Do(func() {
			p.busy = false
			m.react(&r, about)
		})
	}()
}

func (m *match) feelings(w *worker) string {
	words := map[bots.Feeling]string{bots.Hate: "hunts", bots.Love: "is friends with", bots.Fear: "avoids"}
	var all []string
	for _, s := range m.world.Seats() {
		if word := words[w.head.Feels(s.ID)]; word != "" && s.Name != "" {
			all = append(all, word+" "+s.Name)
		}
	}
	return strings.Join(all, ", ")
}

// react carries out what a bot decided.
//
// @param about whom it is about, if the answer does not name anybody who is here.
func (m *match) react(r *banter.Reply, about game.PlayerID) {
	i := slices.IndexFunc(m.crew.bots, func(w *worker) bool { return strings.EqualFold(w.name, r.Bot) })
	if i < 0 {
		return
	}
	w := m.crew.bots[i]
	// Two may have the same name: then it is the one who spoke.
	if r.To != "" && !strings.EqualFold(m.world.NameOf(about), r.To) {
		for _, s := range m.world.Seats() {
			if s.Name != "" && s.ID != w.id && strings.EqualFold(s.Name, r.To) {
				about = s.ID
			}
		}
	}
	delete(m.parlor.vows, vow{w.id, about})
	if r.Do == banter.Hunt {
		m.parlor.vows[vow{w.id, about}] = r.After
	}
	w.feel(about, r.Do)
	if name := m.world.NameOf(about); name != "" && m.worker(about) == nil {
		m.parlor.memory.Learn(w.name, name, r)
	}
	m.write(w, r.Say)
}

// write takes as long as it takes to type.
func (m *match) write(w *worker, text string) {
	if text == "" {
		return
	}
	takes := min(longestTyped, rules.TickRate/2+perKey*utf8.RuneCountInString(text))
	w.head.Type(takes)
	m.parlor.typed = append(m.parlor.typed, typed{at: m.tick + takes, by: w.id, text: text})
}

func (m *match) worker(id game.PlayerID) *worker {
	if i := slices.IndexFunc(m.crew.bots, func(w *worker) bool { return w.id == id }); i >= 0 {
		return m.crew.bots[i]
	}
	return nil
}

// addressed is the bot that a player means: the one they name, or that is after them, or the nearest.
func (m *match) addressed(by game.PlayerID) *worker {
	if len(m.crew.bots) == 0 {
		return nil
	}
	said := strings.ToLower(m.parlor.lines[len(m.parlor.lines)-1].Text)
	for _, w := range m.crew.bots {
		if strings.Contains(said, strings.ToLower(w.name)) {
			return w
		}
	}
	me := m.world.See(by).Focus
	return slices.MinFunc(m.crew.bots, func(a, b *worker) int {
		far := func(w *worker) float64 {
			d := math.Min(me.Distance(m.world.See(w.id).Focus), 5000)
			if w.head.Feels(by) != bots.Nothing {
				d -= 5000
			}
			return d
		}
		return cmp.Compare(far(a), far(b))
	})
}
