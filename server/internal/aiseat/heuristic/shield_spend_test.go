package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// shield_spend_test.go is Config.ShieldSpendTieBreak (shield_spend.go, #8047).

// shieldPick is the bot's 5/5 under an opponent's Murder, three Plains
// open, Teferi's Protection and Flawless Maneuver in hand, and four
// casts on offer in this order: Teferi's Protection, Flawless Maneuver
// for {2}{W}, and Flawless Maneuver free (seed 8300207, turn 5).
func shieldPick(t *testing.T) aiseat.Input {
	t.Helper()
	angel := creature(cardID(1), 0, "Serra Angel", 5, 5)
	kill, item := removal(1, cardID(9), cardID(1))
	tp := shield(cardID(21))
	tp.ManaCost = "{2}{W}"
	fm := spell(cardID(20), 0, "Flawless Maneuver", "{2}{W}")
	fm.Purpose = &protocol.PurposeView{Answers: &[]string{"survive"}}
	v := respond([]protocol.CardView{angel,
		manaLand(cardID(2), 0, "Plains", "Basic Land — Plains", "{W}"),
		manaLand(cardID(3), 0, "Plains", "Basic Land — Plains", "{W}"),
		manaLand(cardID(4), 0, "Plains", "Basic Land — Plains", "{W}"),
	}, kill, item)
	v.Seats[0].Hand = protocol.ZoneView{Kind: "hand", Owner: v.Seats[0].ID, Count: 2, Cards: []protocol.CardView{tp, fm}}
	paidTP := castMove(t, 0, cardID(21), "Cast Teferi's Protection")
	paidTP.Cost = &legal.MoveCost{Mana: "{2}{W}"}
	paidFM := castMove(t, 0, cardID(20), "Cast Flawless Maneuver")
	paidFM.Cost = &legal.MoveCost{Mana: "{2}{W}"}
	free := castMove(t, 0, cardID(20), "Cast Flawless Maneuver (free)")
	free.Params = mustJSON(t, map[string]any{"instance_id": cardID(20), "from_zone": "hand", "alternative_cost": "free"})
	free.Cost = &legal.MoveCost{Mana: "{0}"}
	return input(0, v, passMove(0), paidTP, paidFM, free)
}

// Against a Murder the three casts save the same Angel; the free
// Flawless Maneuver is cast, and Teferi's Protection is kept.
func TestTheCheapestOfEqualShieldsIsCast(t *testing.T) {
	in := shieldPick(t)
	off := withConfig(func(c *heuristic.Config) { c.ShieldSpendTieBreak = false })
	if got := chose(t, in, decide(t, off, in)); got != "Cast Teferi's Protection" {
		t.Fatalf("with ShieldSpendTieBreak off chose %q: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Flawless Maneuver (free)" {
		t.Errorf("chose %q, want the free Flawless Maneuver", got)
	}
	// Without the free cast, the narrower Flawless Maneuver at the same
	// mana beats Teferi's Protection.
	in.Moves = in.Moves[:3]
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Flawless Maneuver" {
		t.Errorf("without the free cast chose %q, want Flawless Maneuver", got)
	}
}

func TestShieldSpendTieBreakIsOffInBaselineConfig(t *testing.T) {
	if heuristic.BaselineConfig().ShieldSpendTieBreak || !heuristic.DefaultConfig().ShieldSpendTieBreak {
		t.Error("ShieldSpendTieBreak: want on in DefaultConfig and off in BaselineConfig")
	}
}
