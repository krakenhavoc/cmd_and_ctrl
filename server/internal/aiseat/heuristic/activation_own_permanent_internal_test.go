package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// activation_own_permanent_internal_test.go, #8350: data99's logged windows,
// each with the bot's own permanent spell on the stack and the turn plan's
// next cast waiting for it, under each switch.

var ownPermanentWindows = map[string]string{
	"testdata/data99-olivia-then-goad.json.gz":          "Laurine, the Diversion:",
	"testdata/data99-nighthawk-then-goad.json.gz":       "Laurine, the Diversion:",
	"testdata/data99-treasurer-then-hydra.json.gz":      "Steelbane Hydra:",
	"testdata/data99-sovereign-then-wolfwillow.json.gz": "Wolfwillow Haven:",
}

func TestActivationWaitsForTheBotsOwnPermanentSpell(t *testing.T) {
	// The goad under Graywater's Fixer, the window the issue opens with, is
	// priced below the bar since roll-up 97's goad prices, so it passes
	// with the switch off too.
	in := loadTestdataInput(t, "testdata/data99-fixer-then-goad.json.gz")
	if got := decideLabel(t, DefaultConfig(), in); got != "Pass priority" {
		t.Errorf("under Graywater's Fixer: chose %q, want to let it resolve", got)
	}
	off := DefaultConfig()
	off.ActivationWaitsForOwnPermanent = false
	for path, was := range ownPermanentWindows {
		in := loadTestdataInput(t, path)
		if got := decideLabel(t, DefaultConfig(), in); got != "Pass priority" {
			t.Errorf("%s: chose %q, want to let the bot's own spell resolve", path, got)
		}
		if got := decideLabel(t, off, in); !strings.HasPrefix(got, was) {
			t.Errorf("%s, switch off: chose %q, want %s as logged", path, got, was)
		}
	}
}

// An opponent's item on the stack may be what the activation answers.
func TestOwnPermanentHoldNotWithAnOpponentsItem(t *testing.T) {
	in := loadTestdataInput(t, "testdata/data99-sovereign-then-wolfwillow.json.gz")
	in.View.StackItems = append(append([]protocol.StackItemView(nil), in.View.StackItems...), protocol.StackItemView{
		ID: "theirs", Kind: "triggered", Controller: in.View.Seats[0].ID, Label: "Their trigger",
	})
	if got := decideLabel(t, DefaultConfig(), in); !strings.HasPrefix(got, "Wolfwillow Haven:") {
		t.Errorf("chose %q, want Wolfwillow Haven as before", got)
	}
}

// A spell that targets (an Aura, removal) is not a permanent spell that
// only enters: the activation may be its response.
func TestOwnPermanentHoldNotForATargetedSpell(t *testing.T) {
	in := loadTestdataInput(t, "testdata/data99-treasurer-then-hydra.json.gz")
	in.View.StackItems = append([]protocol.StackItemView(nil), in.View.StackItems...)
	for i := range in.View.StackItems {
		in.View.StackItems[i].Targets = []protocol.TargetRefView{{Kind: "player", ID: in.View.Seats[1].ID}}
	}
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	for i := range in.Moves {
		if p.activationWaitsForOwnPermanent(st, in.Moves[i]) {
			t.Errorf("%q held under a targeted spell", in.Moves[i].Label)
		}
	}
}

// Redemption Choir's coven is checked as it enters (CR 603.4): the token
// that makes a third power has to come first, so the judged token is made
// with the Choir on the stack.
func TestOwnPermanentHoldNotForAConditionalTrigger(t *testing.T) {
	in := loadStrengthPosition(t, "judged-400063c3-2033-s3")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	for i := range in.Moves {
		if p.activationWaitsForOwnPermanent(st, in.Moves[i]) {
			t.Errorf("%q held under Redemption Choir", in.Moves[i].Label)
		}
	}
	c := st.stackCard(in.View.StackItems[0].SourceCardID)
	if c == nil || !conditionalTrigger(c) {
		t.Fatal("Redemption Choir's coven row is not read as conditional")
	}
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Return target permanent card with mana value 3 or less from your graveyard to the battlefield"}}
	held := false
	for i := range in.Moves {
		held = held || p.activationWaitsForOwnPermanent(st, in.Moves[i])
	}
	if !held {
		t.Error("with the coven word gone, nothing is held: the guard is not what spared the window")
	}
}
