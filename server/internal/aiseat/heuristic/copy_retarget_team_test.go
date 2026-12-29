package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// copy_retarget_team_test.go is #10128: at a team table a copy's new
// target at the teammate's permanent is priced as a loss, as the bot's
// own is (team_losses.go). Seats 0 and 1 are team 1 (teamSeats).

// data165, Emperor table emp-02, seed 16520205, round 6, seq 2617:
// Stella Lee copied the bot's Nature's Claim (at the opposing Swiftfoot
// Boots) and aimed the copy at its emperor's Horn of Greed at +0.40. The
// copy re-picks the Boots; with TeamLosses off it still takes the Horn.
func TestACopyOfRemovalSparesTheTeammatesPermanent(t *testing.T) {
	destroy := &protocol.PurposeView{Answers: &[]string{"remove"}}
	horn := artifact(cardID(1), 1, "Horn of Greed")
	boots := artifact(cardID(2), 2, "Swiftfoot Boots")
	claim := stackSpell(cardID(10), 0, "Nature's Claim", destroy)
	v := newView(teamSeats(30, 30),
		withBattlefield(horn, boots), withTurn(6, 0, "precombat_main"),
		withStack(claim), withStackItems(stackItem(claim.InstanceID, 0, boots.InstanceID)),
		withChoice(copyChoice(claim.InstanceID, "Choose new target artifact or enchantment for the copy (or re-pick the same)")))
	in := input(0, v,
		choiceMove(t, 0, "copy", "Horn", map[string]any{"target": cardTarget(horn.InstanceID)}),
		choiceMove(t, 0, "copy", "Boots", map[string]any{"target": cardTarget(boots.InstanceID)}),
	)
	if got := chose(t, in, decide(t, lossPolicy(true), in)); got != "Boots" {
		t.Errorf("the heuristic chose %q, want the opposing Boots, not the teammate's Horn of Greed", got)
	}
	if got := chose(t, in, decide(t, lossPolicy(false), in)); got != "Horn" {
		t.Errorf("with TeamLosses off the heuristic chose %q; the test no longer shows the difference", got)
	}
}
