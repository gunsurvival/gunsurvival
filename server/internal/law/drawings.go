package law

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"go.starlark.net/syntax"
)

const mostDrawings = 4

var drawingName = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// CutDrawings takes the drawings out of a law: pictures = {"duck": "<path .../>"} at the top level. They
// are for whoever makes pictures of them, and a law in force only has the names of those. What is left
// has as many lines as before, so that messages about it name the right ones.
func CutDrawings(source string) (rest string, drawings map[string]string, err error) {
	file, err := (&syntax.FileOptions{}).Parse("law.star", source, 0)
	if err != nil {
		return source, nil, nil //nolint:nilerr // whoever tries the law says it better
	}
	for _, s := range file.Stmts {
		set, ok := s.(*syntax.AssignStmt)
		if !ok {
			continue
		}
		if name, isName := set.LHS.(*syntax.Ident); !isName || name.Name != "pictures" {
			continue
		}
		dict, ok := set.RHS.(*syntax.DictExpr)
		if !ok {
			return "", nil, errors.New(`pictures has to be written out: {"duck": "<path .../>"}`)
		}
		if len(dict.List) > mostDrawings {
			return "", nil, fmt.Errorf("%d pictures, at most %d", len(dict.List), mostDrawings)
		}
		drawings = map[string]string{}
		for _, e := range dict.List {
			entry, ok := e.(*syntax.DictEntry)
			if !ok {
				continue // there is nothing else in one
			}
			name, isText := textOf(entry.Key)
			drawing, isDrawing := textOf(entry.Value)
			if !isText || !isDrawing || !drawingName.MatchString(name) {
				return "", nil, errors.New("pictures: each needs a name such as duck_king, and its shapes as one string")
			}
			drawings[name] = drawing
		}
		from, to := set.Span()
		lines := strings.SplitAfter(source, "\n")
		first, last := int(from.Line)-1, int(to.Line)-1
		rest = strings.Join(lines[:first], "") + strings.Repeat("\n", last-first+1) + strings.Join(lines[last+1:], "")
		return rest, drawings, nil
	}
	return source, nil, nil
}

func textOf(e syntax.Expr) (string, bool) {
	if l, ok := e.(*syntax.Literal); ok {
		s, isText := l.Value.(string)
		return s, isText
	}
	return "", false
}
