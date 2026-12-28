package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// eot_draw_treasure_test.go is #9922's Config.EndStepDrawOneShotMana
// (eot_draws.go).

// treasureDrawTable is seed 28510103, round 12: mono-blue artifacts in
// seat `active`'s `step`, ten Islands tapped for Treasure Vault's five
// Treasures and the land drop made, with Fact or Fiction and Aetherize in
// hand.
func treasureDrawTable(t *testing.T, treasures, active int, step string) aiseat.Input {
	t.Helper()
	fof := factOrFiction(cardID(20))
	bf := tappedLands(10, 0, 100)
	for i := range treasures {
		bf = append(bf, treasure(cardID(60+i), 0))
	}
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, withHand(fof, aetherize(cardID(21))), landPlayed(1), withLife(12)),
			newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4)),
		},
		withBattlefield(bf...),
		withTurn(42, active, step),
	)
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), castMove(t, 0, fof.InstanceID, "Cast Fact or Fiction"))
}

func noEOTDrawTreasures() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.EndStepDrawOneShotMana = false
	return heuristic.NewWithConfig(c)
}

// Only Treasures pay for Fact or Fiction, and they are still there in the
// end step before the bot's turn: the main phase holds it.
func TestDrawPaidOnlyByTreasuresWaitsForTheEndStep(t *testing.T) {
	in := treasureDrawTable(t, 5, 0, "precombat_main")
	if got := chose(t, in, decide(t, noEOTDrawTreasures(), in)); got != "Cast Fact or Fiction" {
		t.Fatalf("without the switch the heuristic chose %q: the test shows nothing", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" || !strings.HasPrefix(d.Reason, "hold for the end step before my turn") {
		t.Errorf("chose %q (%q), want a pass that holds Fact or Fiction", got, d.Reason)
	}
}

// Six Treasures leave two after it for what it finds: cast now.
func TestDrawWithTreasuresToSpareIsCastNow(t *testing.T) {
	in := treasureDrawTable(t, 6, 0, "precombat_main")
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Fact or Fiction" {
		t.Errorf("chose %q, want Fact or Fiction with two Treasures left for what it finds", got)
	}
}

// The end step before the bot's turn casts it with the Treasures.
func TestDrawPaidByTreasuresIsCastInTheEndStepBeforeMyTurn(t *testing.T) {
	in := treasureDrawTable(t, 5, 3, "end")
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Fact or Fiction" {
		t.Errorf("chose %q, want Fact or Fiction in the end step before the bot's turn", got)
	}
}
