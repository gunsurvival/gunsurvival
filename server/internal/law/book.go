// Package law is what a rule that players come up with looks like: one file, whose first
// part sets numbers and pictures, and whose second part is code that reacts to what happens.
// This package knows every setting, checks a file, and puts all laws in force together. It
// does not know the world: package game carries laws out.
//
// The settings are tables in knobs.go. They check a law, apply it, and describe themselves
// to whoever writes laws ([Reference]), so a new one is one line there.
package law

import (
	"maps"
	"strings"

	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

// Book is the game with all its laws: every number and picture as it is now.
type Book struct {
	rules.Tuning

	World     World
	Guns      map[string]rules.GunKind
	GunLooks  [rules.MaxGuns]GunLook
	Creatures [MaxCreatures]Creature
	// Looks says how things look that have no other place for it.
	Looks  map[string]string
	Screen Screen
}

// World is what only the server has to know. Times are in ticks.
type World struct {
	MaxHealth  int
	Respawn    int
	Protection int
	Regen      float64 // health per second
	Damage     float64 // times what it would be
	Healing    int     // of a medkit
	Crates     int
	Languages  int
	Mischief   bool // things happen to everybody now and then
	Dark       bool
	Hiding     bool // bushes hide people
	Looting    bool // the dead leave their things behind
	// What bots are like, 0..1: how well they aim and react, and how brave they are.
	BotSkill, BotNerve float64
	// Gun is what everybody has when they come to life, "" for empty hands.
	Gun string
	// Start is what everybody gets on top of that, and Loot what crates hold, with
	// how likely each is.
	Start []string
	Loot  map[string]int
}

// GunLook is how a gun and what it shoots look, "" for as always.
type GunLook struct{ Name, Title, Held, Bullet string }

// Called is what players read, or "" for the guns that the game comes with.
func (l *GunLook) Called() string { return called(l.Title, l.Name) }

// Creature is a kind of creature. Those that the game comes with have their own minds.
type Creature struct {
	Name     string
	Title    string
	Look     string
	Radius   float64
	Health   int
	Speed    float64
	Sight    float64
	Mind     string // one of Minds, or "" for its own
	Damage   int
	Every    int // ticks between two bites or shots
	Lifetime int // ticks, 0 for as long as it lives
	Gun      string
	Count    int // the world always has so many
	Drops    []string
	Turns    bool // the picture turns to where it goes, instead of bouncing
	// Changed tells that some law did.
	Changed bool
}

// Called is what players read.
func (c *Creature) Called() string { return called(c.Title, c.Name) }

func called(title, name string) string {
	if title != "" {
		return title
	}
	return strings.ReplaceAll(name, "_", " ")
}

// Screen is what everybody sees the game through.
type Screen struct {
	Turn   float64 // radians
	Flip   bool
	Zoom   float64
	Filter string // one of Filters
	Color  string // over everything, faintly
	Wobble float64
}

const (
	// FirstNewCreature is the first kind that is free for laws.
	FirstNewCreature = 16
	MaxCreatures     = 48
)

// Minds that also mean something elsewhere.
const (
	MindStill = "still"
	MindShoot = "shoot"
)

// Minds are what a creature can have on its mind.
var Minds = []string{"wander", "chase", "flee", "follow", "guard", "circle", MindStill, MindShoot, "charge"}

// Filters are what the whole picture can go through.
var Filters = []string{"none", "gray", "invert", "sepia", "hue", "blur", "pixels", "noise", "night"}

// Sprites are pictures that clients have.
var Sprites = []string{
	"bandit", "cop", "crate", "clown", "gopher", "java", "node", "crab", "python", "elephant", "pod", "bug", "daemon",
	"crawler", "rock", "bush", "grave", "revolver", "ak47", "shotgun", "awp", "uzi", "gatling", "bazooka", "paintgun",
}

// Drawn are the emoji that clients have a picture for in the style of the game. For all
// others they take the one of the system.
var Drawn = []string{
	"🐔", "🦆", "🐌", "🐢", "🐷", "🐝", "🐜", "👻", "🧟", "👊", "🧊", "🌋", "🌪", "💣",
	"💥", "🔥", "⚡", "❄", "🌑", "💡", "🙃", "👑", "🍌", "🎈", "🫧", "🩸", "❤", "💪",
	"🎯", "💀", "🚨", "👁", "🛸", "🔁", "🥔", "🥚", "🕺", "💩", "🐱", "🐶", "🐸", "🐟",
	"🦈", "🚀", "🎲", "⭐", "🍄", "🍕", "🌧", "🧲", "🛡", "⏰", "🦖", "🌵", "🗿", "🧪",
	"🎁", "🤡", "🎵", "📦", "🐘", "🦀", "🐍", "☕", "🐛", "🪦", "🪨", "😈",
}

// GunNames are those that the game comes with, by kind.
var GunNames = [rules.FirstNewGun]string{"", "revolver", "ak47", "shotgun", "awp", "uzi", "gatling", "bazooka", "paintgun"}

// Names keeps the number of each gun and creature that laws invented for as long as some
// law has it, so that it stays the same thing for clients.
type Names struct{ guns, creatures map[string]int }

// Fold puts laws on top of the game as it is. If two change the same thing, the later wins.
func Fold(base *Book, laws []*Law, names *Names) *Book {
	b := *base
	b.Looks = maps.Clone(base.Looks)
	b.Guns = maps.Clone(base.Guns)
	b.World.Loot = maps.Clone(base.World.Loot)
	names.keep(laws)
	for _, l := range laws {
		l.apply(&b, names)
	}
	return &b
}

func (n *Names) keep(laws []*Law) {
	guns, creatures := map[string]int{}, map[string]int{}
	for _, l := range laws {
		for name := range l.guns {
			if at, ok := n.guns[name]; ok {
				guns[name] = at
			}
		}
		for name := range l.creatures {
			if at, ok := n.creatures[name]; ok {
				creatures[name] = at
			}
		}
	}
	n.guns, n.creatures = guns, creatures
}

// number gives a new name the lowest number that is free.
func number(taken map[string]int, name string, first, end int) (int, bool) {
	if at, ok := taken[name]; ok {
		return at, true
	}
	for at := first; at < end; at++ {
		free := true
		for _, other := range taken {
			free = free && other != at
		}
		if free {
			taken[name] = at
			return at, true
		}
	}
	return 0, false
}
