package banter

import (
	"context"
	"hash/fnv"
	"slices"
	"strings"
	"unicode"
)

// Reflexes answer without thinking: for servers without a model, and for when it does not work. They know a few
// words.
type Reflexes struct{}

var (
	insults = []string{
		"noob", "trash", "stupid", "idiot", "dumb", "loser", "suck", "sucks", "fuck", "shit", "bitch", "garbage", "useless", "ez",
		"ngu", "gà", "đm", "dm", "đmm", "dmm", "vcl", "cc", "cặc", "đụ", "địt", "lồn", "óc", "chó", "cút", "đần", "rác", "phế", "khùng", "điên",
	}
	kindness = []string{"sorry", "friend", "friends", "love", "please", "peace", "thanks", "xin", "lỗi", "bạn", "yêu", "thương", "tha", "cảm", "hoà", "hòa"}
)

type phrases struct{ angry, gloats, friendly, killed, died []string }

var english = phrases{
	angry:    []string{"?", "ok and", "u mad", "come here then", "who asked", "say that again"},
	gloats:   []string{"lmao", "u done?", "what was that", "ok", "still mad?"},
	friendly: []string{"ok", "sure", "dont shoot me then", "fine"},
	killed:   []string{"lol", "ez", "oops", "saw u"},
	died:     []string{"bro what", "lag", "where did that come from", "ok nice", "no ammo ffs"},
}

var vietnamese = phrases{
	angry:    []string{"?", "cay à", "đợi t tí", "nói nhiều v", "r lại đây", "chửi t hả"},
	gloats:   []string{"=))", "nói nữa đi", "tưởng sao", "cay chưa", "ủa đâu r"},
	friendly: []string{"ok", "ừ thôi", "đừng bắn t là đc", "đi chung k"},
	killed:   []string{"=))", "ủa", "thấy r nha", "hên v"},
	died:     []string{"má", "lag vl", "ủa từ đâu z", "hết đạn đúng lúc", "cay v"},
}

func pickBy(text string, many int) int {
	h := fnv.New32a()
	_, _ = h.Write([]byte(text))
	return int(h.Sum32() % uint32(many)) //nolint:gosec // a handful
}

// Answer is a [Talker].
func (Reflexes) Answer(_ context.Context, s *Scene) Reply {
	r := Reply{Bot: s.Near, To: s.To}
	said := ""
	if n := len(s.Lines); n > 0 {
		said = s.Lines[n-1].Text
	}
	lines := english
	if isVietnamese(s.Lines) {
		lines = vietnamese
	}
	one := func(of []string, salt string) string {
		return of[pickBy(said+s.To+s.Near+salt+s.Event, len(of))]
	}
	words := strings.FieldsFunc(strings.ToLower(said), func(c rune) bool { return !unicode.IsLetter(c) })
	has := func(any1 []string) bool {
		return slices.ContainsFunc(words, func(w string) bool { return slices.Contains(any1, w) })
	}
	switch {
	case strings.Contains(s.Event, eventKilled):
		r.Say = one(lines.killed, "")
	case strings.HasSuffix(s.Event, eventBack):
		return Reply{} // it takes a memory to say something about that
	case s.Event != "":
		r.Say = one(lines.died, "")
	case has(insults):
		r.Do, r.Say, r.After, r.Remember = Hunt, one(lines.angry, ""), one(lines.gloats, "after"), "said: "+said
	case has(kindness):
		r.Do, r.Say = Befriend, one(lines.friendly, "")
	default:
		return Reply{}
	}
	return r
}

const (
	eventKilled = " just killed "
	eventBack   = " is back, and they know each other from before"
)

// Back is the event that a player came whom a bot remembers.
func Back(player string) string { return player + eventBack }

// Killed is the event that a bot killed somebody, and the other way around.
func Killed(killer, victim string) string { return killer + eventKilled + victim }

// Died is the event that a bot was killed.
func Died(victim, killer string) string { return victim + " was just killed by " + killer }

func isVietnamese(lines []Line) bool {
	for _, l := range lines {
		if !l.Bot && strings.ContainsFunc(strings.ToLower(l.Text), func(c rune) bool {
			return strings.ContainsRune("ăâđêôơưạảấầẩẫậắằẳẵặẹẻẽếềểễệỉịọỏốồổỗộớờởỡợụủứừửữựỳỵỷỹ", c)
		}) {
			return true
		}
	}
	return false
}
