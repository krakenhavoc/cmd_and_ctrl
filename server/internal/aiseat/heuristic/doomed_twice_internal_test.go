package heuristic

import (
	"compress/gzip"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// loadWindow is a decision window kept in testdata/<name>.json.gz.
func loadWindow(t *testing.T, name string) aiseat.Input {
	t.Helper()
	f, err := os.Open("testdata/" + name + ".json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	var pos struct {
		Input aiseat.Input `json:"input"`
	}
	if err := json.NewDecoder(zr).Decode(&pos); err != nil {
		t.Fatal(err)
	}
	return pos.Input
}

const (
	pathAt      = "Discover 4: Cast Path to Exile from exile targeting "
	heartsToken = "Glass-Cast Heart: {B}, {T}, Pay 1 life: Create a 1/1 white and black Vampire creature token with lifelink."
	copyEarth   = "Cast Reverberate targeting Earth"
)

// TestRemovalSkipsWhatAnEntersExileTakes is #9182's first window: the
// bot's Bronzebeak Foragers trigger is exiling Legion Lieutenant, so Path
// to Exile goes at the next best creature.
func TestRemovalSkipsWhatAnEntersExileTakes(t *testing.T) {
	in := loadWindow(t, "9182-path-under-foragers")
	if got, want := decideLabel(t, DefaultConfig(), in), pathAt+"Redemption Choir"; got != want {
		t.Errorf("chose %q, want %q", got, want)
	}
	off := DefaultConfig()
	off.StackDoomReadsEachExile = false
	if got, want := decideLabel(t, off, in), pathAt+"Legion Lieutenant"; got != want {
		t.Errorf("switch off: chose %q, want %q as before", got, want)
	}
	// The trigger with another pick at that seat leaves the Lieutenant the
	// best target.
	for i := range in.View.StackItems {
		if it := &in.View.StackItems[i]; strings.HasPrefix(it.Label, "Bronzebeak Foragers") {
			it.Targets = it.Targets[1:]
		}
	}
	if got, want := decideLabel(t, DefaultConfig(), in), pathAt+"Legion Lieutenant"; got != want {
		t.Errorf("Lieutenant not picked: chose %q, want %q", got, want)
	}
}

// TestTokenIsMadeAfterTheSweep is #9182's second window: the 1/1 waits for
// the bot's own Fumigate.
func TestTokenIsMadeAfterTheSweep(t *testing.T) {
	in := loadWindow(t, "9182-token-under-fumigate")
	if got := decideLabel(t, DefaultConfig(), in); got != "Pass priority" {
		t.Errorf("chose %q, want to let Fumigate resolve", got)
	}
	off := DefaultConfig()
	off.TokenWaitsForSweep = false
	if got := decideLabel(t, off, in); got != heartsToken {
		t.Errorf("switch off: chose %q, want the token as before", got)
	}
}

// A token the sweep leaves, or may leave, is made now.
func TestTokenNotHeldForASweepItSurvives(t *testing.T) {
	for name, c := range map[string]struct {
		sweep protocol.SweepView
		held  bool
	}{
		"destroy all creatures": {protocol.SweepView{Matches: "creatures", How: "destroy"}, true},
		"1 damage to each":      {protocol.SweepView{Matches: "creatures", How: "damage", Amount: 1}, true},
		"mana value 4 or more":  {protocol.SweepView{Matches: "creatures_mana_value_4_or_greater", How: "destroy"}, false},
		"artifacts":             {protocol.SweepView{Matches: "artifacts", How: "destroy"}, false},
		"non-Vampires":          {protocol.SweepView{Matches: "creatures", How: "destroy", SparesSubtype: "Vampire"}, false},
		"opponents' creatures":  {protocol.SweepView{Matches: "creatures", How: "destroy", OpponentsOnly: true}, false},
		"some creatures":        {protocol.SweepView{Matches: "creatures", How: "destroy", Partial: true}, false},
	} {
		in := loadWindow(t, "9182-token-under-fumigate")
		for i := range in.View.Stack.Cards {
			in.View.Stack.Cards[i].Purpose = &protocol.PurposeView{Sweep: &c.sweep}
		}
		if got := decideLabel(t, DefaultConfig(), in); (got == "Pass priority") != c.held {
			t.Errorf("%s: chose %q, held = %v", name, got, c.held)
		}
	}
}

// TestCopyOfASweepThatKillsEverything is #9182's third window: Reverberate
// at an opponent's Earth for X=6, on a board with nothing over 5 toughness.
func TestCopyOfASweepThatKillsEverything(t *testing.T) {
	in := loadWindow(t, "9182-copy-of-earth")
	if got := decideLabel(t, DefaultConfig(), in); got == copyEarth {
		t.Errorf("copied an Earth that already kills everything")
	}
	off := DefaultConfig()
	off.CopyCountsOriginalSweep = false
	if got := decideLabel(t, off, in); got != copyEarth {
		t.Errorf("switch off: chose %q, want %q as before", got, copyEarth)
	}
}

// copyOfEarthValue is what cfg pays for a copy of the window's Earth cast
// for x, on the board edit leaves.
func copyOfEarthValue(t *testing.T, cfg Config, x int, edit func(*state)) float64 {
	t.Helper()
	in := loadWindow(t, "9182-copy-of-earth")
	in.View.StackItems[0].XValue = x
	p := NewWithConfig(cfg)
	st := p.newState(in)
	if edit != nil {
		edit(st)
	}
	v, ok := p.copyPickValue(st, targetRef{Kind: "card", ID: in.View.StackItems[0].SourceCardID}, &protocol.TargetPurposeView{Copies: true})
	if !ok {
		t.Fatal("the copy is not priced")
	}
	if st.sweptBefore != nil {
		t.Error("the original's sweep is still read after the copy was priced")
	}
	return v
}

// The copy is worth what it kills past the original: two damage sweeps add
// up, two destroys don't, and an original that is countered or spares its
// caster leaves the copy its whole price or the caster's board.
func TestCopyOfASweepCountsWhatTheOriginalLeaves(t *testing.T) {
	cfg := DefaultConfig()
	off := cfg
	off.CopyCountsOriginalSweep = false
	if got := copyOfEarthValue(t, cfg, 6, nil); got != 0 {
		t.Errorf("X=6 kills everything: the copy is worth %.2f, want 0", got)
	}
	// Two Earths for 3 are 6 damage: the copy kills the 5/5 Gonti and the
	// 1/4 Scaretiller, which one Earth for 3 leaves.
	bigger := func(st *state) { // only an opponent's 5/5 lives through X=3
		for _, c := range st.bf {
			if isCreature(c) && c.Name != "Gonti, Canny Acquisitor" {
				c.Toughness = min(c.Toughness, 3)
			}
		}
	}
	if got := copyOfEarthValue(t, cfg, 3, bigger); got <= 0 {
		t.Errorf("X=3 leaves a 5/5 the copy kills: worth %.2f, want more than 0", got)
	}
	if got := copyOfEarthValue(t, cfg, 2, bigger); got <= 0 {
		// 2+2 kills the 3-toughness creatures.
		t.Errorf("X=2 leaves 3-toughness creatures the copy kills: worth %.2f, want more than 0", got)
	}
	destroy := func(opponentsOnly bool) func(*state) {
		return func(st *state) {
			for _, c := range st.stack {
				c.Purpose = &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "destroy", OpponentsOnly: opponentsOnly}}
			}
		}
	}
	if got := copyOfEarthValue(t, cfg, 6, destroy(false)); got != 0 {
		t.Errorf("a second destroy of everything is worth %.2f, want 0", got)
	}
	// Plague Wind spares its caster; the bot's copy spares the bot.
	if got := copyOfEarthValue(t, cfg, 6, destroy(true)); got <= 0 {
		t.Errorf("the caster's board, spared by the original, is worth %.2f to the copy, want more than 0", got)
	}
	countered := func(st *state) {
		st.view.StackItems = append(st.view.StackItems[:1:1], protocol.StackItemView{
			ID: "chalice", Kind: "triggered", Controller: st.me, CountersSpell: st.view.StackItems[0].ID})
	}
	if got, want := copyOfEarthValue(t, cfg, 6, countered), copyOfEarthValue(t, off, 6, countered); got != want || got <= 0 {
		t.Errorf("with the original countered the copy is worth %.2f, want its whole price %.2f", got, want)
	}
}
