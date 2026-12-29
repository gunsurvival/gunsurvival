package law

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"go.starlark.net/starlark"
	"go.starlark.net/syntax"

	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

const (
	maxSource = 32 << 10
	maxName   = 18
	maxText   = 160
	maxClause = 90
	// More than that nobody reads while the world waits.
	mostClauses = 4
	// A file only defines things, which takes few steps.
	maxLoadSteps = 200_000
	mostOfAKind  = 12 // guns or creatures in one law
	mostThings   = 24 // in a list of things
	mostLookRune = 12
)

// Law is one rule in force, or proposed. It never changes.
type Law struct {
	Source string
	Icon   string // a look that stands for it
	Name   string
	Text   string // what it does, for players
	// Clauses are the details, if there are any.
	Clauses []string
	Hooks   map[string]*starlark.Function

	world     map[string]float64
	start     []string
	gun       *string // that everybody starts with
	loot      map[string]int
	guns      map[string]gunChange
	creatures map[string]creatureChange
	looks     map[string]string
	screen    map[string]float64
	filter    string
	color     string
}

type gunChange struct {
	base    string
	numbers map[string]float64
	look    GunLook
}

type creatureChange struct {
	numbers map[string]float64
	texts   map[string]string // look, mind, gun
	drops   []string
}

// Settings that several tables have.
const (
	lookKey   = "look"
	mindKey   = "mind"
	gunKey    = "gun"
	damageKey = "damage"
	titleKey  = "title"
)

// allGuns stands for every gun there is.
const allGuns = "all"

var dialect = &syntax.FileOptions{Set: true, While: true, TopLevelControl: true, GlobalReassign: true, Recursion: true}

// Parse checks a law and returns it. The error lists everything that is wrong with it, for
// whoever wrote it.
//
// @param functions what its code can call
// @param base the game without laws, for the names that are there.
func Parse(source string, functions starlark.StringDict, base *Book) (*Law, error) {
	if len(source) > maxSource {
		return nil, fmt.Errorf("the law has %d bytes, at most %d are allowed", len(source), maxSource)
	}
	thread := &starlark.Thread{Name: "law", Print: func(*starlark.Thread, string) {}}
	thread.SetMaxExecutionSteps(maxLoadSteps)
	globals, err := run(thread, source, functions)
	if err != nil {
		return nil, err
	}
	r := reader{base: base}
	l := &Law{Source: source, Hooks: map[string]*starlark.Function{}}
	l.Icon = r.look(orNone(globals["icon"]), "icon")
	l.Name = r.words(globals["name"], "name", maxName)
	l.Text = r.words(globals["text"], "text", maxText)
	if v := globals["clauses"]; v != nil {
		l.Clauses = r.clauses(v)
	}
	r.settings(l, globals)
	for name, value := range globals {
		if f, ok := value.(*starlark.Function); ok && strings.HasPrefix(name, "on_") {
			if _, known := Hooks[name]; !known {
				r.wrongf("%s: nothing calls that. There are %s", name, strings.Join(slices.Sorted(maps.Keys(Hooks)), ", "))
			}
			l.Hooks[name] = f
		}
	}
	return l, errors.Join(r.problems...)
}

// run executes the file of a law. A table and a function may share their name, such as creatures:
// a call always means the function.
func run(thread *starlark.Thread, source string, functions starlark.StringDict) (starlark.StringDict, error) {
	file, err := dialect.Parse("law.star", source, 0)
	if err != nil {
		return nil, explain(err)
	}
	known := maps.Clone(functions)
	syntax.Walk(file, func(n syntax.Node) bool {
		call, ok := n.(*syntax.CallExpr)
		if !ok {
			return true
		}
		name, ok := call.Fn.(*syntax.Ident)
		if ok && slices.Contains(Tables, name.Name) && functions[name.Name] != nil {
			other := name.Name + "()" // no law can write that name
			known[other] = functions[name.Name]
			name.Name = other
		}
		return true
	})
	program, err := starlark.FileProgram(file, known.Has)
	if err != nil {
		return nil, explain(err)
	}
	globals, err := program.Init(thread, known)
	if err != nil {
		return nil, explain(err)
	}
	globals.Freeze()
	return globals, nil
}

// Change is a law that only sets something, for code that does so while it runs.
//
// @param tables the same as in a file: world, guns, creatures, looks and screen.
func Change(tables starlark.StringDict, base *Book) (*Law, error) {
	r, l := reader{base: base}, &Law{}
	for name := range tables {
		if !slices.Contains(Tables, name) {
			r.wrongf("%s: there is no such setting. There are %s", name, strings.Join(Tables, ", "))
		}
	}
	r.settings(l, tables)
	return l, errors.Join(r.problems...)
}

// Tables are the settings of a law.
var Tables = []string{"world", "guns", "creatures", "looks", "screen"}

func orNone(v starlark.Value) starlark.Value {
	if v == nil {
		return starlark.None
	}
	return v
}

func explain(err error) error {
	if e, ok := errors.AsType[*starlark.EvalError](err); ok {
		return errors.New(e.Backtrace())
	}
	return err
}

// reader collects what is wrong instead of stopping at the first mistake.
type reader struct {
	base     *Book
	problems []error
}

func (r *reader) wrongf(format string, about ...any) {
	r.problems = append(r.problems, fmt.Errorf(format, about...))
}

func (r *reader) words(v starlark.Value, what string, most int) string {
	s, ok := starlark.AsString(v)
	if !ok || strings.TrimSpace(s) == "" {
		r.wrongf("%s: missing. Write %s = \"...\"", what, what)
		return ""
	}
	if n := utf8.RuneCountInString(s); n > most {
		r.wrongf("%s: %d characters, at most %d", what, n, most)
	}
	return CleanText(s, most)
}

func (r *reader) clauses(v starlark.Value) []string {
	all := r.list(v, "clauses")
	if len(all) > mostClauses {
		r.wrongf("clauses: %d, at most %d", len(all), mostClauses)
	}
	for i, clause := range all {
		all[i] = r.words(starlark.String(clause), "clauses", maxClause)
	}
	return all
}

// CleanText leaves one line of printable text.
func CleanText(s string, most int) string {
	line := strings.Map(func(c rune) rune {
		if unicode.IsSpace(c) {
			return ' '
		}
		if unicode.IsControl(c) || c == utf8.RuneError {
			return -1
		}
		return c
	}, s)
	runes := []rune(strings.TrimSpace(line))
	return string(runes[:min(len(runes), most)])
}

// table goes through a dict with names as its keys.
func (r *reader) table(v starlark.Value, what string, each func(key string, value starlark.Value)) {
	if v == nil || v == starlark.None {
		return
	}
	d, ok := v.(*starlark.Dict)
	if !ok {
		r.wrongf("%s: must be a dict", what)
		return
	}
	for _, item := range d.Items() {
		key, ok := starlark.AsString(item[0])
		if !ok {
			r.wrongf("%s: the key %s must be a string", what, item[0])
			continue
		}
		each(key, item[1])
	}
}

func (r *reader) number(v starlark.Value, what string, low, high float64) (float64, bool) {
	if b, ok := v.(starlark.Bool); ok {
		return flag(bool(b)), true
	}
	f, ok := starlark.AsFloat(v)
	if !ok {
		r.wrongf("%s: must be a number, not %s", what, v.Type())
		return 0, false
	}
	if !(f >= low && f <= high) {
		r.wrongf("%s: %v is outside of %.4g..%.4g", what, v, low, high)
		return 0, false
	}
	return f, true
}

func (r *reader) list(v starlark.Value, what string) []string {
	seq, ok := v.(starlark.Iterable)
	if _, isText := v.(starlark.String); !ok || isText {
		r.wrongf("%s: must be a list of names", what)
		return nil
	}
	var all []string
	for item := range starlark.Elements(seq) {
		s, ok := starlark.AsString(item)
		if !ok {
			r.wrongf("%s: %s is not a name", what, item)
			continue
		}
		all = append(all, s)
	}
	if len(all) > mostThings {
		r.wrongf("%s: %d entries, at most %d", what, len(all), mostThings)
		return nil
	}
	return all
}

// set reads a number of one of the tables of settings.
func set[T any](r *reader, knobs []knob[T], into map[string]float64, key, what string, v starlark.Value, others ...string) {
	k := find(knobs, key)
	if k == nil {
		r.wrongf("%s: there is no such setting. There are %s", what, strings.Join(append(others, names(knobs)...), ", "))
		return
	}
	if f, ok := r.number(v, what, k.min, k.max); ok {
		into[key] = f
	}
}

func (r *reader) settings(l *Law, tables starlark.StringDict) {
	r.world(l, tables["world"])
	r.guns(l, tables["guns"])
	r.creatures(l, tables["creatures"])
	r.looks(l, tables["looks"])
	r.screen(l, tables["screen"])
	r.things(l)
}

func (r *reader) world(l *Law, v starlark.Value) {
	l.world = map[string]float64{}
	r.table(v, "world", func(key string, value starlark.Value) {
		what := "world." + key
		switch key {
		case "start":
			l.start = r.list(value, what)
			if l.start == nil {
				l.start = []string{}
			}
		case gunKey:
			gun, ok := starlark.AsString(value)
			if !ok {
				r.wrongf("%s: must be the name of a gun, or \"\" for empty hands", what)
			}
			l.gun = &gun
		case "loot":
			l.loot = map[string]int{}
			r.table(value, what, func(thing string, share starlark.Value) {
				if f, ok := r.number(share, what+"."+thing, 0, 1000); ok {
					l.loot[thing] = whole(f)
				}
			})
		default:
			set(r, worldKnobs, l.world, key, what, value, "start", "loot", gunKey)
		}
	})
}

func (r *reader) guns(l *Law, v starlark.Value) {
	l.guns = map[string]gunChange{}
	r.table(v, "guns", func(name string, value starlark.Value) {
		what := "guns." + name
		change := gunChange{numbers: map[string]float64{}}
		r.table(value, what, func(key string, value starlark.Value) {
			at := what + "." + key
			switch key {
			case "base":
				change.base = r.oneOf(value, at, GunNames[1:])
			case lookKey:
				change.look.Held = r.look(value, at)
			case "bullet":
				change.look.Bullet = r.look(value, at)
			case titleKey:
				change.look.Title = r.words(value, at, maxName)
			default:
				set(r, gunKnobs, change.numbers, key, at, value, "base", lookKey, "bullet", titleKey)
			}
		})
		_, known := r.base.Guns[name]
		if !known && name != allGuns {
			r.name(name, what)
			if change.base == "" {
				r.wrongf("%s: a new gun needs a base, one of %s", what, strings.Join(GunNames[1:], ", "))
			}
			change.look.Name = name
		}
		l.guns[name] = change
	})
	r.most(len(l.guns), "guns")
}

func (r *reader) creatures(l *Law, v starlark.Value) {
	l.creatures = map[string]creatureChange{}
	r.table(v, "creatures", func(name string, value starlark.Value) {
		what := "creatures." + name
		change := creatureChange{numbers: map[string]float64{}, texts: map[string]string{}}
		r.table(value, what, func(key string, value starlark.Value) {
			at := what + "." + key
			switch key {
			case lookKey:
				change.texts[key] = r.look(value, at)
			case mindKey:
				change.texts[key] = r.oneOf(value, at, Minds)
			case gunKey:
				change.texts[key], _ = starlark.AsString(value)
			case titleKey:
				change.texts[key] = r.words(value, at, maxName)
			case "drops":
				change.drops = r.list(value, at)
			default:
				set(r, creatureKnobs, change.numbers, key, at, value, lookKey, mindKey, gunKey, titleKey, "drops")
			}
		})
		if r.base.creature(name) < 0 {
			r.name(name, what)
			for _, needed := range []string{lookKey, mindKey} {
				if change.texts[needed] == "" {
					r.wrongf("%s: a new creature needs a %s", what, needed)
				}
			}
		}
		l.creatures[name] = change
	})
	r.most(len(l.creatures), "creatures")
}

func (r *reader) looks(l *Law, v starlark.Value) {
	l.looks = map[string]string{}
	r.table(v, "looks", func(key string, value starlark.Value) {
		what := "looks." + key
		if _, known := lookNames[key]; !known {
			r.wrongf("%s: there is no such thing. There are %s", what, strings.Join(slices.Sorted(maps.Keys(lookNames)), ", "))
			return
		}
		if key == "ground" {
			l.looks[key] = r.color(value, what)
			return
		}
		l.looks[key] = r.look(value, what)
	})
}

func (r *reader) screen(l *Law, v starlark.Value) {
	l.screen = map[string]float64{}
	r.table(v, "screen", func(key string, value starlark.Value) {
		what := "screen." + key
		switch key {
		case "filter":
			l.filter = r.oneOf(value, what, Filters)
		case "color":
			l.color = r.color(value, what)
		default:
			set(r, screenKnobs, l.screen, key, what, value, "filter", "color")
		}
	})
}

// things checks names that can be those of the law's own guns.
func (r *reader) things(l *Law) {
	check := func(what string, names []string) {
		for _, name := range names {
			if _, own := l.guns[name]; !own && !r.base.IsThing(name) {
				r.wrongf("%s: there is no %q. There are %s, and the guns", what, name, strings.Join(OtherThings, ", "))
			}
		}
	}
	check("world.start", l.start)
	if l.gun != nil && *l.gun != "" {
		if _, own := l.guns[*l.gun]; !own && r.base.Guns[*l.gun] == rules.NoGun {
			r.wrongf("world.gun: there is no gun %q", *l.gun)
		}
	}
	check("world.loot", slices.Sorted(maps.Keys(l.loot)))
	for name, c := range l.creatures {
		check("creatures."+name+".drops", c.drops)
		if g := c.texts[gunKey]; g != "" {
			if _, own := l.guns[g]; !own && r.base.Guns[g] == rules.NoGun {
				r.wrongf("creatures.%s.gun: there is no gun %q", name, g)
			}
		}
	}
}

// OtherThings are what can lie on the ground besides guns.
var OtherThings = []string{"ammo", "medkit", "box", "sudo", "cookie", "go", "java", "node", "python", "rust", "php"}

// IsThing tells whether something of that name can lie on the ground.
func (b *Book) IsThing(name string) bool {
	return slices.Contains(OtherThings, name) || b.Guns[name] != rules.NoGun
}

func (r *reader) oneOf(v starlark.Value, what string, allowed []string) string {
	s, _ := starlark.AsString(v)
	if !slices.Contains(allowed, s) {
		r.wrongf("%s: %s is not one of %s", what, v, strings.Join(allowed, ", "))
		return ""
	}
	return s
}

func (r *reader) most(n int, what string) {
	if n > mostOfAKind {
		r.wrongf("%s: %d of them, at most %d", what, n, mostOfAKind)
	}
}

var (
	namePattern    = regexp.MustCompile(`^[a-z][a-z0-9_]{0,23}$`)
	colorPattern   = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	picturePattern = regexp.MustCompile(`^pic:[0-9a-f]{16}$`)
)

func (r *reader) name(s, what string) {
	if !namePattern.MatchString(s) || s == allGuns {
		r.wrongf("%s: a name has up to 24 lower case letters, digits and _", what)
	}
}

func (r *reader) color(v starlark.Value, what string) string {
	s, _ := starlark.AsString(v)
	if !IsColor(s) {
		r.wrongf("%s: %s is not a color such as #ff8800", what, v)
		return ""
	}
	return s
}

func (r *reader) look(v starlark.Value, what string) string {
	s, _ := starlark.AsString(v)
	if !IsLook(s) {
		r.wrongf("%s: %s is not a look: an emoji, \"pic:...\" from the pictures tool, or \"sprite:...\" with one of %s", what, v, strings.Join(Sprites, ", "))
		return ""
	}
	return s
}

// IsColor tells whether clients can draw in it.
func IsColor(s string) bool { return colorPattern.MatchString(s) }

// IsLook tells whether clients can draw it.
func IsLook(s string) bool {
	if name, ok := strings.CutPrefix(s, "sprite:"); ok {
		return slices.Contains(Sprites, name)
	}
	if strings.HasPrefix(s, "pic:") {
		return picturePattern.MatchString(s)
	}
	return s != "" && utf8.RuneCountInString(s) <= mostLookRune && CleanText(s, mostLookRune) == s
}

func (b *Book) creature(name string) int {
	return slices.IndexFunc(b.Creatures[:], func(c Creature) bool { return c.Name == name && name != "" })
}
