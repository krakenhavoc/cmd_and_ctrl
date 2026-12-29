package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// flash_hold_player_targets_test.go is #10117's
// Config.HoldPlayerTargetTokens (flash_hold_player_targets.go).

const coppercoatsLabel = "Cast Call the Coppercoats targeting heuristic1"

// coppercoats is Call the Coppercoats as the catalog declares it.
func coppercoats(id string) protocol.CardView {
	c := spell(id, 0, "Call the Coppercoats", "{2}{W}")
	c.TypeLine = "Instant"
	c.Purpose = &protocol.PurposeView{EmptyWhen: "without_targets", Answers: &[]string{"makes_blocker"},
		TokensCounted: "target_opponents_creatures", CreatureTokenPower: 1, CreatureTokenToughness: 1}
	return c
}

// coppercoatsTable is bot325's mono-white-weenie board (seed 3251502,
// round 4) cut down: seat 0 with Call the Coppercoats in hand and three
// untapped lands of any colour, seat 1 with three creatures, in seat
// `active`'s `step`, with the land drop made.
func coppercoatsTable(t *testing.T, active int, step string) aiseat.Input {
	t.Helper()
	cc := coppercoats(cardID(20))
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, withHand(cc), landPlayed(1)),
			newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4)),
		},
		withBattlefield(append(manaLandsAnyColour(3),
			creature(cardID(30), 1, "Grizzly Bears", 2, 2),
			creature(cardID(31), 1, "Hill Giant", 3, 3),
			creature(cardID(32), 1, "Elvish Mystic", 1, 1))...),
		withTurn(9, active, step),
	)
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), castMove(t, 0, cc.InstanceID, coppercoatsLabel, playerTarget(1)))
}

func noPlayerTargetTokens() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HoldPlayerTargetTokens = false
	return heuristic.NewWithConfig(c)
}

// In its own main phase the Soldiers would be summoning sick: the bot
// holds the card, and casts it in the end step before its turn, not in
// an earlier opponent's.
func TestPlayerTargetTokensWaitForTheEndStepBeforeMyTurn(t *testing.T) {
	main := coppercoatsTable(t, 0, "precombat_main")
	if got := chose(t, main, decide(t, noPlayerTargetTokens(), main)); got != coppercoatsLabel {
		t.Fatalf("switch off: the heuristic chose %q in its main phase; the test shows nothing", got)
	}
	if got := chose(t, main, decide(t, heuristic.New(), main)); got != "Pass priority" {
		t.Errorf("in its own main phase the heuristic chose %q, want to hold Call the Coppercoats", got)
	}
	early := coppercoatsTable(t, 1, "end")
	if got := chose(t, early, decide(t, heuristic.New(), early)); got != "Pass priority" {
		t.Errorf("in seat 1's end step the heuristic chose %q, want to wait for seat 3's", got)
	}
	last := coppercoatsTable(t, 3, "end")
	if got := chose(t, last, decide(t, heuristic.New(), last)); got != coppercoatsLabel {
		t.Errorf("in the end step before its turn the heuristic chose %q, want Call the Coppercoats", got)
	}
}
