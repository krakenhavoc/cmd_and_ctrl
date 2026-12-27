package testsds

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// empty_without_targets_test.go pins #8414 (#3615 judged86): Finale of
// Promise, whose two "up to one" clauses are its whole effect, declares
// EmptyWhen "without_targets", so the bot doesn't cast it with no
// target. In seed 8696205, round 5, it cast it for X=8 with only an
// enchantment in its graveyard. The declaration is refused off the card
// and on a card with a clause that must pick a target.
func TestFinaleOfPromiseDeclaresEmptyWithoutTargets(t *testing.T) {
	spec, ok := effects.Lookup("d6fafb50-9531-4fbf-bb1e-ebb4dd39281c")
	if !ok || spec.Name != "Finale of Promise" {
		t.Fatalf("spec = %q, %v", spec.Name, ok)
	}
	if spec.Purpose.EmptyWhen != game.EmptyWithoutTargets {
		t.Errorf("EmptyWhen = %q, want %q", spec.Purpose.EmptyWhen, game.EmptyWithoutTargets)
	}
	for i := 0; i < spec.Targets.ClauseCount(); i++ {
		if spec.Targets.Clause(i).Min != 0 {
			t.Errorf("clause %d has Min %d, want 0", i, spec.Targets.Clause(i).Min)
		}
	}
}

func TestEmptyWithoutTargetsIsRefusedWhereItCannotHold(t *testing.T) {
	p := game.Purpose{EmptyWhen: game.EmptyWithoutTargets}
	if msg := effectstest.Refusal(func() { effects.CheckPurpose("X", "ability 0", effects.PurposeOnActivated, p) }); !strings.Contains(msg, "#8414") {
		t.Errorf("on an activated row: refusal %q, want #8414's", msg)
	}
	effects.CheckPurpose("X", "card", effects.PurposeOnCard, p)
	for _, tc := range []struct {
		name string
		spec effects.Spec
	}{
		{"no target", effects.Spec{Name: "X", Purpose: p}},
		{"a clause that must pick", effects.Spec{Name: "X", Purpose: p, Targets: effects.Clauses(
			effects.TargetCardInGraveyard("up to one target instant card from your graveyard", effects.Instant(), effects.YouOwn()).WithCount(0, 1),
			effects.TargetCardInGraveyard("target sorcery card from your graveyard", effects.Sorcery(), effects.YouOwn()),
		)}},
	} {
		if msg := effectstest.Refusal(func() { effects.CheckSpecPurposes(tc.spec) }); !strings.Contains(msg, "#8414") {
			t.Errorf("%s: refusal %q, want #8414's", tc.name, msg)
		}
	}
}

// emptyWithoutTargetsExceptions are the spells whose every target clause
// can pick none but which still do something cast with no target, so
// they don't declare EmptyWhen "without_targets" (#8689). Each says what
// the untargeted part is, from its Oracle text.
var emptyWithoutTargetsExceptions = map[string]string{
	// It draws or loots.
	"Bone Harvest":            "draws a card",
	"Calamitous Tide":         "draws two, then discards",
	"Courageous Resolve":      "draws a card",
	"Footbottom Feast":        "draws a card",
	"Forever Young":           "draws a card",
	"Frantic Salvage":         "draws a card",
	"Gravepurge":              "draws a card",
	"Illusionist's Stratagem": "draws a card",
	"Phantasmal Form":         "draws a card",
	"Plunge into Winter":      "scries 1 and draws a card",
	"Repel the Darkness":      "draws a card",
	"Rime Chill":              "draws a card",
	"Scale the Heights":       "gains life, draws a card and allows a land",
	"Scrollshift":             "draws a card",
	"Shoulder to Shoulder":    "draws a card",
	"Snow Day":                "draws two, then discards",
	"Stall for Time":          "draws a card",
	"Sway of Illusion":        "draws a card",
	"Urborg Uprising":         "draws a card",
	"Water Whip":              "draws two cards",
	"Wheel and Deal":          "draws a card",
	"Witch's Mark":            "may discard a card to draw two",
	"Macabre Waltz":           "discards a card",
	"Shreds of Sanity":        "discards a card",
	// It makes a token or a counter of its own.
	"Adverse Conditions":       "creates an Eldrazi Scion",
	"Banishing Slash":          "may create a Samurai",
	"Bleeding Edge":            "amasses",
	"Convert to Slime":         "its delirium Ooze enters even when nothing was destroyed",
	"Expose Evil":              "investigates",
	"Gathering of Darkness":    "amasses",
	"Gold Rush":                "creates a Treasure",
	"Lost in the Spirit World": "creates a Spirit",
	"Mourner's Surprise":       "creates a Mercenary",
	"Mutant Chain Reaction":    "creates a Mutagen",
	"Out Cold":                 "investigates",
	"Rat Out":                  "creates a Rat",
	"Repel Intruders":          "creates two Kithkin if {W} was spent",
	"Rotten Reunion":           "creates a Zombie",
	"Second Breakfast":         "creates a Food",
	"Spider Food":              "creates a Food",
	"The Art of Tea":           "creates a Food",
	"Treason of Isengard":      "amasses",
	"True Ancestry":            "creates a Clue",
	"Tam's Resistance":         "empowers Jace",
	// It searches, looks at or plays from its library.
	"Basri's Aegis":           "may search for Basri",
	"Dovin's Dismissal":       "may search for Dovin",
	"Grasping Current":        "searches for Jace",
	"Jace's Ruse":             "may search for Jace",
	"Rhythmic Water Vortex":   "searches for Mu Yanling",
	"Proctor's Gaze":          "searches for a basic land",
	"Campus Renovation":       "exiles two cards to play",
	"Cathartic Operation":     "seeks two cards",
	"Daring Discovery":        "discovers 4",
	"Walk with the Ancestors": "discovers 4",
	"Stress Dream":            "looks at two cards and keeps one",
	"Study Break":             "learns",
	"Fates' Reversal":         "ventures into the dungeon",
	"Horses of the Bruinen":   "scries 1 and the Ring tempts you",
	"Sea God's Revenge":       "scries 1",
	"Sudden Storm":            "scries 1",
	"Unnerving Grasp":         "manifests dread",
	// It gains life.
	"Hazel's Nocturne":    "drains each opponent for 2",
	"Pull from the Grave": "gains 2 life",
	"Tandem Tactics":      "gains 2 life",
	"Turn the Earth":      "gains 2 life",
	// Another untargeted clause.
	"Argivian Welcome":     "gives a card in hand flash",
	"Avatar's Wrath":       "airbends every other creature",
	"Baral's Expertise":    "casts a spell for free",
	"Black Sun's Twilight": "returns a creature card at X 5 or more",
	"Desecrate Reality":    "adamant returns a permanent card",
	"Explosive Getaway":    "deals 4 damage to each creature",
	"Finale of Eternity":   "returns every creature card at X 10 or more",
	"Hostile Takeover":     "deals 3 damage to each creature",
	"Impractical Joke":     "stops damage prevention this turn",
	"Jolted Awake":         "gives you two energy",
	"Mega Flare":           "kicked, creates a Dragon",
	"Morningtide's Light":  "prevents damage to you",
	"Singularity Rupture":  "destroys all creatures",
	"Storm the Seedcore":   "gives your creatures vigilance and trample",
	"Undercity Upheaval":   "gives your creatures vigilance",
	"Unity of Purpose":     "untaps your creatures with +1/+1 counters",
	"Waxing Moon":          "gives your creatures trample",
	"Waste Management":     "kicked, it targets a player's graveyard",
	"Song of Inspiration":  "rolls a d20",
	"Serene Remembrance":   "shuffles itself into its owner's library",
	// A card's other face (#8713), read as its own spell: each does
	// something beside what its optional targets pick.
	"Authority":         "gives your creatures vigilance",
	"Dusk Sight":        "draws a card",
	"Restorative Burst": "each player gains 4 life",
	"Skimming Strike":   "draws a card",
}

// TestUpToSpellsDeclareEmptyWithoutTargets is #8689's sweep: every spell
// in the catalog whose target clauses can all pick none, and whose whole
// effect is on what they pick, declares EmptyWhen "without_targets", so
// the bot doesn't spend it on nothing. A new card of the shape declares
// it, or joins emptyWithoutTargetsExceptions with what it does untargeted.
func TestUpToSpellsDeclareEmptyWithoutTargets(t *testing.T) {
	declared, seen := 0, map[string]bool{}
	for _, spec := range effects.All() {
		// A second face ("<oracle>#1") is a spell of its own, priced by its
		// own purpose (CardFaceView.Purpose, #8713).
		if spec.Targets == nil || spec.OnResolve == nil {
			continue
		}
		optional := true
		for i := 0; i < spec.Targets.ClauseCount(); i++ {
			optional = optional && spec.Targets.Clause(i).Min == 0
		}
		if !optional {
			continue
		}
		_, excepted := emptyWithoutTargetsExceptions[spec.Name]
		seen[spec.Name] = true
		switch empty := spec.Purpose.EmptyWhen == game.EmptyWithoutTargets; {
		case empty && excepted:
			t.Errorf("%s declares EmptyWhen %q and is listed as doing something without a target (%s)", spec.Name, game.EmptyWithoutTargets, emptyWithoutTargetsExceptions[spec.Name])
		case empty:
			declared++
		case !excepted:
			t.Errorf("%s: every target clause can pick none; declare EmptyWhen game.EmptyWithoutTargets, or list what it does without a target in emptyWithoutTargetsExceptions (#8689)", spec.Name)
		}
	}
	for name := range emptyWithoutTargetsExceptions {
		if !seen[name] {
			t.Errorf("%s is listed in emptyWithoutTargetsExceptions but is no registered spell whose targets are all optional", name)
		}
	}
	if declared < 200 {
		t.Errorf("%d spells declare EmptyWhen %q, want the 220-odd #8689 swept", declared, game.EmptyWithoutTargets)
	}
}
