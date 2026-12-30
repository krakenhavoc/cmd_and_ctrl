package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// eot_draw_treasure_test.go is #9922: endStepDraw (eot_draws.go, under
// Config.HoldDrawsForEndStep) pays the held draw with one-shot mana when
// lands and rocks can't, and #9911's stranded-answer check reads the same
// units.

// treasureDrawTable is seed 28510103, round 12: mono-blue artifacts in
// seat `active`'s `step`, ten Islands tapped for Treasure Vault's five
// Treasures and the land drop made, with Fact or Fiction and Aetherize in
// hand (without the Aetherize when answer is false).
func treasureDrawTable(t *testing.T, treasures, active int, step string, answer bool) aiseat.Input {
	t.Helper()
	fof := factOrFiction(cardID(20))
	hand := []protocol.CardView{fof}
	if answer {
		hand = append(hand, aetherize(cardID(21)))
	}
	bf := tappedLands(10, 0, 100)
	for i := range treasures {
		bf = append(bf, treasure(cardID(60+i), 0))
	}
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, withHand(hand...), landPlayed(1), withLife(12)),
			newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4)),
		},
		withBattlefield(bf...),
		withTurn(42, active, step),
	)
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), castMove(t, 0, fof.InstanceID, "Cast Fact or Fiction"))
}

// Only Treasures pay for Fact or Fiction, and they are still there in the
// end step before the bot's turn: the main phase holds it.
func TestDrawPaidOnlyByTreasuresWaitsForTheEndStep(t *testing.T) {
	in := treasureDrawTable(t, 5, 0, "precombat_main", true)
	if got := chose(t, in, decide(t, noEOTDraws(), in)); got != "Cast Fact or Fiction" {
		t.Fatalf("without the hold the heuristic chose %q: the test shows nothing", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" || !strings.HasPrefix(d.Reason, "hold for the end step before my turn") {
		t.Errorf("chose %q (%q), want a pass that holds Fact or Fiction", got, d.Reason)
	}
}

// Six Treasures leave two after it for what it finds, and no answer is
// in hand: cast now.
func TestDrawWithTreasuresToSpareIsCastNow(t *testing.T) {
	in := treasureDrawTable(t, 6, 0, "precombat_main", false)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Fact or Fiction" {
		t.Errorf("chose %q, want Fact or Fiction with two Treasures left for what it finds", got)
	}
}

// Six Treasures pay Aetherize now, and the two Fact or Fiction leaves
// don't: #9911's stranded-answer check reads the Treasures too, so the
// draw waits for the end step and Aetherize stays castable through the
// opponents' turns.
func TestDrawWithTreasuresToSpareKeepsTheAnswer(t *testing.T) {
	in := treasureDrawTable(t, 6, 0, "precombat_main", true)
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" || !strings.HasPrefix(d.Reason, "hold for the end step before my turn") {
		t.Errorf("chose %q (%q), want a pass that keeps Aetherize castable", got, d.Reason)
	}
}

// The end step before the bot's turn casts it with the Treasures.
func TestDrawPaidByTreasuresIsCastInTheEndStepBeforeMyTurn(t *testing.T) {
	in := treasureDrawTable(t, 5, 3, "end", true)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Fact or Fiction" {
		t.Errorf("chose %q, want Fact or Fiction in the end step before the bot's turn", got)
	}
}
