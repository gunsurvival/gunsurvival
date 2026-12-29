// Package banter is what bots say, and what they make of what is said to them. A model answers in the language and
// the tone of whoever wrote, and decides how the bot takes it. It knows no world and moves nobody: package match
// carries out what it says, as far as a bot can do that.
package banter

import "context"

// Deed is what a bot does about somebody from now on.
type Deed string

const (
	Nothing  Deed = ""
	Hunt     Deed = "hunt"
	Befriend Deed = "befriend"
	Avoid    Deed = "avoid"
	Forgive  Deed = "forgive"
)

// Line is something that was said.
type Line struct {
	Who, Text string
	Bot       bool
}

// Someone is a bot that could answer.
type Someone struct {
	Name string
	// Feels is how it stands to others, such as "hunts Bean".
	Feels string
	// Knows is what it remembers about those who play.
	Knows []Acquaintance
}

// Scene is what is going on.
type Scene struct {
	Bots    []Someone
	Players []string
	// Lines are the last ones, the newest at the end.
	Lines []Line
	// Event just happened, "" if somebody wrote something.
	Event string
	// To is the player whom it is about.
	To string
	// Near is the bot that most likely feels addressed.
	Near string
	Laws []string
}

// Reply is what one bot does. A zero one is silence.
type Reply struct {
	Bot string `json:"bot"`
	Say string `json:"say"`
	Do  Deed   `json:"do"`
	To  string `json:"to"`
	// After is what it says once it got whom it hunts.
	After string `json:"after"`
	// Remember is a new note about that player, and Forget are the IDs of those that are not true any more.
	Remember string   `json:"remember"`
	Forget   []string `json:"forget"`
}

// Talker answers for the bots. It may take seconds.
type Talker interface {
	Answer(ctx context.Context, s *Scene) Reply
}
