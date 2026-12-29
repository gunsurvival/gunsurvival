package banter

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	notesEach   = 5
	longestNote = 100 // characters
	// peopleEach is how many players one bot remembers. Those it met longest ago make room.
	peopleEach = 40
	// grudgeLasts is for how long a feeling is still there when they meet again.
	grudgeLasts = 24 * time.Hour
)

// Note is one thing that a bot remembers about a player.
type Note struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

// Acquaintance is all that a bot knows about a player from before.
type Acquaintance struct {
	Name  string `json:"name"`
	Notes []Note `json:"notes,omitempty"`
	// Feels is the last deed that it decided on.
	Feels Deed `json:"feels,omitempty"`
	// Killed is how often the bot killed them, and Died how often they killed it.
	Killed int       `json:"killed,omitempty"`
	Died   int       `json:"died,omitempty"`
	Met    time.Time `json:"met"`
}

// Memory is what bots know from before, by their names: they come and go, and stay themselves. Players have no
// accounts, so whoever takes the name of somebody takes over their enemies too.
type Memory struct {
	path string

	mu     sync.Mutex
	saving sync.Mutex
	dirty  bool
	kept   kept
}

type kept struct {
	LastID int                        `json:"last_id"`
	Bots   map[string][]*Acquaintance `json:"bots"`
}

// OpenMemory reads what was saved, if anything.
//
// @param path of the file, or "" to forget everything when the server stops.
func OpenMemory(path string) (*Memory, error) {
	m := &Memory{path: path, kept: kept{Bots: map[string][]*Acquaintance{}}}
	if path == "" {
		return m, nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return m, nil
	}
	if err != nil {
		return nil, fmt.Errorf("open the memory of the bots: %w", err)
	}
	if err = json.Unmarshal(data, &m.kept); err != nil {
		return nil, fmt.Errorf("read the memory of the bots in %s: %w", path, err)
	}
	if m.kept.Bots == nil {
		m.kept.Bots = map[string][]*Acquaintance{}
	}
	return m, nil
}

// Save writes down what changed since the last time.
func (m *Memory) Save() error {
	m.saving.Lock()
	defer m.saving.Unlock()
	m.mu.Lock()
	if !m.dirty || m.path == "" {
		m.mu.Unlock()
		return nil
	}
	m.dirty = false
	data, err := json.Marshal(&m.kept)
	m.mu.Unlock()
	if err != nil {
		return fmt.Errorf("write the memory of the bots: %w", err)
	}
	// A server that dies meanwhile must not leave half a file.
	const private = 0o600
	next := m.path + ".new"
	if err = os.WriteFile(next, data, private); err != nil {
		return fmt.Errorf("save the memory of the bots: %w", err)
	}
	if err = os.Rename(next, m.path); err != nil {
		return fmt.Errorf("save the memory of the bots: %w", err)
	}
	return nil
}

// Of is what a bot knows about a player. Nothing yet is fine.
func (m *Memory) Of(bot, player string) Acquaintance {
	m.mu.Lock()
	defer m.mu.Unlock()
	a := m.find(bot, player)
	if a == nil {
		return Acquaintance{Name: player}
	}
	known := *a
	known.Notes = slices.Clone(a.Notes)
	if time.Since(a.Met) > grudgeLasts {
		known.Feels = Nothing
	}
	return known
}

// Learn keeps what a bot made of a player.
func (m *Memory) Learn(bot, player string, r *Reply) {
	note := strings.TrimSpace(strings.Join(strings.Fields(r.Remember), " "))
	if runes := []rune(note); len(runes) > longestNote {
		note = string(runes[:longestNote])
	}
	if note == "" && len(r.Forget) == 0 && r.Do == Nothing {
		return
	}
	m.change(bot, player, func(a *Acquaintance) {
		a.Notes = slices.DeleteFunc(a.Notes, func(n Note) bool { return slices.Contains(r.Forget, n.ID) })
		if note != "" {
			m.kept.LastID++
			a.Notes = append(a.Notes, Note{ID: "n" + strconv.Itoa(m.kept.LastID), Text: note})
			a.Notes = a.Notes[max(0, len(a.Notes)-notesEach):]
		}
		switch r.Do {
		case Nothing:
		case Forgive:
			a.Feels = Nothing
		case Hunt, Befriend, Avoid:
			a.Feels = r.Do
		default:
		}
	})
}

// Fought counts a death between the two.
func (m *Memory) Fought(bot, player string, botWon bool) {
	m.change(bot, player, func(a *Acquaintance) {
		if botWon {
			a.Killed++
		} else {
			a.Died++
		}
	})
}

func (m *Memory) change(bot, player string, f func(a *Acquaintance)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	a := m.find(bot, player)
	if a == nil {
		a = &Acquaintance{Name: player}
	}
	f(a)
	a.Met = time.Now()
	m.dirty = true
	// The one it met last is at the end.
	all := slices.DeleteFunc(m.kept.Bots[bot], func(other *Acquaintance) bool { return other.Name == player })
	all = append(all, a)
	m.kept.Bots[bot] = all[max(0, len(all)-peopleEach):]
}

func (m *Memory) find(bot, player string) *Acquaintance {
	for _, a := range m.kept.Bots[bot] {
		if a.Name == player {
			return a
		}
	}
	return nil
}
