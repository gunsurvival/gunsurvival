package game

// words gives short texts a number, because snapshots are only made of numbers. Everybody
// is told what a number stands for.
type words struct {
	all   []Word // by number, without the 0 that stands for no text
	fresh []Word // that nobody was told yet
}

// Word is a text and its number.
type Word struct {
	Number int
	Text   string
	used   uint32
}

// MaxWords fit into a byte.
const MaxWords = 255

// Word returns the number of a text. When there are too many, the one that nobody used for
// the longest time is forgotten.
func (w *World) Word(text string) int {
	if text == "" {
		return 0
	}
	oldest := 0
	for i := range w.words.all {
		if w.words.all[i].Text == text {
			w.words.all[i].used = w.tick
			return i + 1
		}
		if w.words.all[i].used < w.words.all[oldest].used {
			oldest = i
		}
	}
	if len(w.words.all) < MaxWords {
		oldest = len(w.words.all)
		w.words.all = append(w.words.all, Word{})
	}
	word := Word{Number: oldest + 1, Text: text, used: w.tick}
	w.words.all[oldest] = word
	w.words.fresh = append(w.words.fresh, word)
	return word.Number
}

// Words are all of them, for somebody new.
func (w *World) Words() []Word { return w.words.all }

// TakeWords returns those that are new since the last call.
func (w *World) TakeWords() []Word {
	fresh := w.words.fresh
	w.words.fresh = nil
	return fresh
}
