package heuristic

import (
	"strings"
	"testing"
)

// ward_sacrifice_pick_test.go is #9788 (judged121): seed 12110300, round 8.
// Tempt with Mayhem's copy of Eldrazi Confluence targets Ulamog's
// Dreadsire, whose ward asks for "a permanent with mana value 1 or
// greater". The recorded pick declared no destination, so every candidate
// scored the flat 0.5 and the bot gave up Satya, Aetherflux Genius, its
// commander, before Arcane Signet. The ward's pick now declares
// game.ChooseSacrifice (effects/ward.go), which the bot prices as an
// edict's pick: give up the least.
func TestWardSacrificePickGivesUpTheLeast(t *testing.T) {
	in := loadTestdataInput(t, "testdata/9788-ward-under-dreadsire.json.gz")
	if got := windowPick(t, in, nil); !strings.HasSuffix(got, "choose Satya, Aetherflux Genius") {
		t.Errorf("the recorded, undeclared pick chose %q; the test shows no difference", got)
	}
	in = loadTestdataInput(t, "testdata/9788-ward-under-dreadsire.json.gz")
	in.View.PendingChoices[0].ChooseDestination = chooseSacrifice
	if got := windowPick(t, in, nil); !strings.HasSuffix(got, "choose Arcane Signet") {
		t.Errorf("chose %q, want Arcane Signet, the least of Satya, Conversion Apparatus and the Signet", got)
	}
}
