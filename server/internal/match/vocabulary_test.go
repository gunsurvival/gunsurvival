package match

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"testing"

	pb "github.com/gunsurvival/gunsurvival/server/gen/gunsurvival/v1"
	"github.com/gunsurvival/gunsurvival/server/internal/game"
	"github.com/gunsurvival/gunsurvival/server/internal/law"
	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

var update = flag.Bool("update", false, "rewrite testdata/vocabulary.json")

const vocabularyFile = "testdata/vocabulary.json"

// The numbers that stand for things in snapshots, which the client's entities.ts repeats.
// Its vocabulary.test.ts checks them against the file that this test writes.
func TestVocabularyMatchesFixture(t *testing.T) {
	t.Parallel()
	got := map[string]map[string]int{
		"Gun": {
			"None": int(rules.NoGun), "Revolver": int(rules.Revolver), "AK47": int(rules.AK47), "Shotgun": int(rules.Shotgun),
			"AWP": int(rules.AWP), "Uzi": int(rules.Uzi), "Gatling": int(rules.Gatling), "Bazooka": int(rules.Bazooka),
			"PaintGun": int(rules.PaintGun),
		},
		"ItemKind": {
			"Ammo": int(game.AmmoItem), "Medkit": int(game.MedkitItem), "Gun": int(game.GunItem), "Box": int(game.BoxItem),
			"Runtime": int(game.RuntimeItem), "Sudo": int(game.SudoItem), "Cookie": int(game.CookieItem),
		},
		"Runtime": {
			"None": int(game.NoRuntime), "Go": int(game.Golang), "Java": int(game.Java), "Node": int(game.Node),
			"Python": int(game.Python), "Rust": int(game.Rust), "PHP": int(game.PHP),
		},
		"BeastKind": {
			"Daemon": int(game.Daemon), "Crawler": int(game.Crawler), "Clown": int(game.Clown), "Runaway": int(game.Runaway),
			"Gopher": int(game.Gopher), "Goroutine": int(game.Goroutine), "Cup": int(game.Cup), "Package": int(game.Package),
			"Crab": int(game.Crab), "Snake": int(game.Snake), "Elephant": int(game.Elephant), "Pod": int(game.Pod), "Bug": int(game.Bug),
		},
		"What": {
			"Explosion": int(game.Explosion), "Rustle": int(game.Rustle), "Taunt": int(game.Taunt), "CrateHit": int(game.CrateHit),
			"CrateBroke": int(game.CrateBroke), "Pickup": int(game.Pickup), "Bite": int(game.Bite), "Splat": int(game.Splat),
			"Paged": int(game.Paged), "Honk": int(game.Honk), "Death": int(game.Death), "Squeal": int(game.Squeal),
			"Incoming": int(game.Incoming), "Poof": int(game.Poof), "Reborn": int(game.Reborn), "Borrowed": int(game.Borrowed),
			"Restarted": int(game.Restarted), "Bugged": int(game.Bugged), "Fixed": int(game.Fixed), "Regression": int(game.Regression),
			"Answered": int(game.Answered), "Duplicate": int(game.Duplicate), "Rooted": int(game.Rooted),
			"Smoke": int(game.Smoke), "Rise": int(game.Rise), "Sparkle": int(game.Sparkle),
		},
		"Mischief": {
			"NpmInstall": int(game.NpmInstall), "StandUp": int(game.StandUp), "OnCall": int(game.OnCall),
			"FridayDeploy": int(game.FridayDeploy), "Docker": int(game.Docker), "MergeConflict": int(game.MergeConflict),
			"KubectlApply": int(game.KubectlApply), "DarkMode": int(game.DarkMode), "StopTheWorld": int(game.StopTheWorld), "CookieConsent": int(game.CookieConsent),
			"DropTable": int(game.DropTable), "Sudo": int(game.Sudo), "Wish": int(game.Wish),
		},
		"Cause": {
			"Bullet": int(pb.Cause_CAUSE_BULLET), "Ricochet": int(pb.Cause_CAUSE_RICOCHET), "Blast": int(pb.Cause_CAUSE_BLAST),
			"Daemon": int(pb.Cause_CAUSE_DAEMON), "Crawler": int(pb.Cause_CAUSE_CRAWLER), "Clown": int(pb.Cause_CAUSE_CLOWN),
			"Crab": int(pb.Cause_CAUSE_CRAB), "Python": int(pb.Cause_CAUSE_PYTHON), "Elephant": int(pb.Cause_CAUSE_ELEPHANT),
			"Sky": int(pb.Cause_CAUSE_SKY), "Pod": int(pb.Cause_CAUSE_POD),
			"Creature": int(pb.Cause_CAUSE_CREATURE), "Law": int(pb.Cause_CAUSE_LAW),
		},
		"counts":        {"epitaphs": game.Epitaphs, "nameLength": maxNameLength, "itemRadius": game.ItemRadius, "darkSight": game.DarkSight},
		"radiusOfBeast": {},
	}
	for name, kind := range got["BeastKind"] {
		got["radiusOfBeast"][name] = int(game.BeastKind(kind).Radius())
	}
	all := map[string]any{"drawn": law.Drawn}
	for name, numbers := range got {
		all[name] = numbers
	}
	data, err := json.MarshalIndent(all, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	data = append(data, '\n')
	if *update {
		if err = os.WriteFile(vocabularyFile, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(vocabularyFile)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, want) {
		t.Fatal("the numbers changed: if that is intended, run make fixtures")
	}
}
