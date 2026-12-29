package suite

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestActivationTimingPositions pins bot282's windows: Loran of the Third
// Path's {T} draw waits in the bot's own main phase
// (Config.TapDrawCreaturesWait, #9785), and Rogue's Passage waits for the
// beginning of combat (Config.EvasionGrantsWaitForCombat, #9784). Each is
// missed with its switch off. judged31's judged-4d469080-1732-s1 (Loran
// with seven cards in hand) is met by the same switch.
func TestActivationTimingPositions(t *testing.T) {
	for id, off := range map[string]func(*heuristic.Config){
		"tap-draw-8d0e71fb-1308-s3":       func(c *heuristic.Config) { c.TapDrawCreaturesWait = false },
		"tap-draw-3c656cfe-1105-s0":       func(c *heuristic.Config) { c.TapDrawCreaturesWait = false },
		"judged-4d469080-1732-s1":         func(c *heuristic.Config) { c.TapDrawCreaturesWait = false },
		"passage-combat-ad8715a0-1582-s0": func(c *heuristic.Config) { c.EvasionGrantsWaitForCombat = false },
		"passage-combat-3110d270-1583-s0": func(c *heuristic.Config) { c.EvasionGrantsWaitForCombat = false },
	} {
		check7652(t, issue7652Position(t, id), off)
	}
}

// loranWindow is tap-draw-8d0e71fb-1308-s3's input with only the pass
// and Loran's draw on offer.
func loranWindow(t *testing.T) aiseat.Input {
	t.Helper()
	in := issue7652Position(t, "tap-draw-8d0e71fb-1308-s3").Input
	var moves []legal.Move
	for _, m := range in.Moves {
		if m.Kind == legal.KindPass || strings.HasPrefix(m.Label, "Loran of the Third Path: {T}") {
			moves = append(moves, m)
		}
	}
	in.Moves = moves
	return in
}

func loranChosen(t *testing.T, in aiseat.Input) (bool, string) {
	t.Helper()
	d, err := heuristic.New().Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	return strings.HasPrefix(in.Moves[d.Index].Label, "Loran"), in.Moves[d.Index].Label + " (" + d.Reason + ")"
}

// The same Loran, with the casts the bot held set aside: the card it
// draws is then its one use of the mana, so it is tapped now, unless the
// cleanup would discard it. With the land drop open it is tapped whatever
// the hand holds, and in the end step before the bot's turn it is
// tapped.
func TestLoranTakenWhereTheCardHasAUse(t *testing.T) {
	spare := loranWindow(t)
	if ok, chose := loranChosen(t, spare); !ok {
		t.Errorf("no cast on offer, mana up: chose %s; want Loran", chose)
	}
	me := slices.IndexFunc(spare.View.Seats, func(p protocol.PlayerView) bool { return p.ID == spare.Seat.String() })
	full := func(in aiseat.Input) aiseat.Input {
		in.View.Seats = slices.Clone(in.View.Seats)
		in.View.Seats[me].Hand.Count = in.View.Seats[me].MaxHandSize
		return in
	}

	if ok, chose := loranChosen(t, full(loranWindow(t))); ok {
		t.Errorf("a full hand: chose %s; want the pass, the cleanup would discard", chose)
	}
	cfg := heuristic.DefaultConfig()
	cfg.TapDrawCreaturesWait = false
	if d, _ := heuristic.NewWithConfig(cfg).Decide(context.Background(), full(loranWindow(t))); d.Index < 0 ||
		!strings.HasPrefix(full(loranWindow(t)).Moves[d.Index].Label, "Loran") {
		t.Errorf("a full hand, switch off: want Loran, or the test shows nothing")
	}

	land := full(loranWindow(t))
	land.View.Seats[me].LandsPlayedThisTurn = 0
	if ok, chose := loranChosen(t, land); !ok {
		t.Errorf("land drop open, no land on offer: chose %s; want Loran", chose)
	}

	end := loranWindow(t)
	end.View.Turn.Step = "end"
	end.View.Turn.ActiveSeat = (me + 3) % 4
	end.View.Turn.PriorityHolder = me
	end.View.Turn.NextSeat = &me
	if ok, chose := loranChosen(t, end); !ok {
		t.Errorf("end step before my turn: chose %s; want Loran", chose)
	}
}

// The Passage held in passage-combat-ad8715a0-1582-s0's precombat main is
// taken in the beginning of combat, where only the instant-speed moves
// are on offer.
func TestPassageTakenInTheBeginningOfCombat(t *testing.T) {
	in := issue7652Position(t, "passage-combat-ad8715a0-1582-s0").Input
	var moves []legal.Move
	for _, m := range in.Moves {
		if m.Kind == legal.KindPass || strings.HasPrefix(m.Label, "Rogue's Passage: {4}") {
			moves = append(moves, m)
		}
	}
	in.Moves = moves
	pol := heuristic.New()
	if d, _ := pol.Decide(context.Background(), in); strings.HasPrefix(in.Moves[d.Index].Label, "Rogue's Passage") {
		t.Fatalf("precombat main: chose %s (%s); want it held", in.Moves[d.Index].Label, d.Reason)
	}
	in.View.Turn.Step = "begin_combat"
	if d, _ := pol.Decide(context.Background(), in); !strings.HasPrefix(in.Moves[d.Index].Label, "Rogue's Passage") {
		t.Errorf("beginning of combat: chose %s (%s); want the Passage", in.Moves[d.Index].Label, d.Reason)
	}
}
