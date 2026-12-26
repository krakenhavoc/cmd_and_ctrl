package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestSearchSeesEnterPayoffsOnItsWindow pins #7317's
// Config.SearchEnterPayoffs on the window it was written for: Goblin Matron
// with Purphoros out. The frozen view predates Siege-Gang Commander's
// declared tokens, so the position stays a known miss; with the purpose the
// catalog now declares on the offered card (TestCreatureTokenDeclarations),
// today's heuristic takes it, and with the switch off it does not.
func TestSearchSeesEnterPayoffsOnItsWindow(t *testing.T) {
	const id, name = "judged-e5628af8-1402-s0", "Siege-Gang Commander"
	off := heuristic.DefaultConfig()
	off.SearchEnterPayoffs = false
	// #8111's SearchPricesEnters prices Siege-Gang's three tokens
	// themselves, which takes it here too; off, so only the triggers its
	// entry fires are measured.
	off.SearchPricesEnters = false
	// #8411's TutorPicksReadSearchDest prices Matron's pick to hand as a
	// card in hand, which counts the tokens as well; off, for the same
	// reason.
	off.TutorPicksReadSearchDest = false
	for _, p := range loadStrength(t) {
		if p.ID != id {
			continue
		}
		choices := append([]protocol.PendingChoiceView(nil), p.Input.View.PendingChoices...)
		opts := append([]protocol.CardView(nil), choices[0].Options...)
		found := false
		for i := range opts {
			if opts[i].Name == name {
				opts[i].Purpose = &protocol.PurposeView{Tokens: 3, CreatureTokens: 3}
				found = true
			}
		}
		if !found {
			t.Fatalf("%s: %s is not offered", id, name)
		}
		choices[0].Options = opts
		p.Input.View.PendingChoices = choices
		live := []Position{p}
		if r := Run(context.Background(), live, heuristic.New(), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
			t.Errorf("%s with the declared tokens: today's heuristic chose %q (%s)", id, r.Label, r.Reason)
		}
		if r := Run(context.Background(), live, heuristic.NewWithConfig(off), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
			t.Errorf("%s agrees with SearchEnterPayoffs off too; the switch is not what fixes it", id)
		}
		return
	}
	t.Fatalf("%s is not in %s", id, strengthDir)
}
