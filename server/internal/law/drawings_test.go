package law

import (
	"strings"
	"testing"
)

func TestCutDrawings(t *testing.T) {
	t.Parallel()
	source := "name = \"Ducks\"\npictures = {\n    \"duck\": '''<path d=\"M1 1\"/>\n<path/>''',\n}\nlook = \"pic:duck\"\n"
	rest, drawings, err := CutDrawings(source)
	if err != nil || len(drawings) != 1 || drawings["duck"] != "<path d=\"M1 1\"/>\n<path/>" {
		t.Fatal(drawings, err)
	}
	if want := "name = \"Ducks\"\n\n\n\n\nlook = \"pic:duck\"\n"; rest != want {
		t.Errorf("%q", rest)
	}
	for _, same := range []string{"name = \"Ducks\"\n", "this is ( no law"} {
		if rest, drawings, err := CutDrawings(same); rest != same || drawings != nil || err != nil {
			t.Error(rest, drawings, err)
		}
	}
	for _, bad := range []string{"pictures = 3", "pictures = {\"a\": 3}", "pictures = {\"A b\": \"x\"}", "pictures = {" + strings.Repeat("\"a\": \"x\", ", 9) + "}"} {
		if _, _, err := CutDrawings(bad); err == nil {
			t.Error("took", bad)
		}
	}
}
