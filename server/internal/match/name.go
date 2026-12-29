package match

import (
	"strings"
	"unicode"
)

const maxNameLength = 16

// What players are called who do not want to say.
var nicknames = []string{
	"Captain Potato", "Bush Wookiee", "Sir Misses A Lot", "Reload Enjoyer", "Definitely Crate", "Daemon Snack",
	"Lag Is My Excuse", "Clown Intern", "Free Loot", "Uncle Ricochet", "Grandma AWP", "Bot (Not A Bot)",
	"Unpaid Extra", "Rock Hugger", "Tactical Noodle", "Mr. Oops",
}

// cleanName always finds something to call a player.
func cleanName(name string, player uint32) string {
	if clean := cleanLine(name, maxNameLength); clean != "" {
		return clean
	}
	return nicknames[int(player)%len(nicknames)]
}

// cleanLine makes any text fit for display: printable, on one line and short.
func cleanLine(text string, most int) string {
	text = strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return ' '
		case !unicode.IsPrint(r), r == unicode.ReplacementChar:
			return -1
		default:
			return r
		}
	}, text)
	runes := []rune(strings.Join(strings.Fields(text), " "))
	return strings.TrimSpace(string(runes[:min(len(runes), most)]))
}
