package suite

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestOutletKeepsTheCommander8554 pins judged97's 9700300 round-9 window
// (#8554): Teysa Karlov, just recast, and Yawgmoth, Thran Physician the
// bot's only creatures, nothing on the stack. With
// Config.OutletChargesCommander the bot keeps its commander; off, it
// sacrifices her for a card and a -1/-1 counter on Purphoros, as develop
// did.
func TestOutletKeepsTheCommander8554(t *testing.T) {
	pos := issue7652Position(t, "judged-e4121da6-1613-s0")
	run := func(cfg heuristic.Config) Result {
		return Run(context.Background(), []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]
	}
	if r := run(heuristic.DefaultConfig()); r.Outcome != OutcomeAgree {
		t.Errorf("today's heuristic chose %s (%s), want a pass", r.Label, r.Reason)
	}
	cfg := heuristic.DefaultConfig()
	cfg.OutletChargesCommander = false
	if r := run(cfg); r.Outcome != OutcomeRejectHit {
		t.Errorf("with the switch off the heuristic chose %s (%s), not the sacrifice; the switch is not what fixes it", r.Label, r.Reason)
	}
}

// TestOutletChargesTheCommander8554 is the 9700304 round-6 window. The
// recast charge lowers the sacrifice of Teysa by what it costs: the price
// of the counter on Covetous Dragon, the move develop chose, falls. (#8557
// prices that counter as the shrink it is, so the bot now casts Doomed
// Traveler: TestYawgmothCounterIsNotRemoval8557.)
func TestOutletChargesTheCommander8554(t *testing.T) {
	pos := issue7652Position(t, "judged-f4c94d59-1029-s0")
	priceOf := func(cfg heuristic.Config) float64 {
		_, tr, err := heuristic.NewWithConfig(cfg).DecideTraced(context.Background(), pos.Input)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range tr.Candidates {
			if strings.HasSuffix(pos.Input.Moves[c.Index].Label, "targeting Covetous Dragon") {
				return c.Value
			}
		}
		t.Fatal("no candidate price for the counter on Covetous Dragon")
		return 0
	}
	off := heuristic.DefaultConfig()
	off.OutletChargesCommander = false
	if on, was := priceOf(heuristic.DefaultConfig()), priceOf(off); on >= was-1 {
		t.Errorf("the sacrifice of Teysa is priced %+.2f with the charge and %+.2f without; want the recast's charge off it", on, was)
	}
}

// TestOutletStillSpendsADoomedCommander8554 is the done-when's other
// half: the 9700300 window with an opponent's Mortify aimed at Teysa on
// the stack. She is lost whatever the bot does, so the recast charge
// scales to nothing and giving her to Yawgmoth (or the Altar) in response
// is the use-it-or-lose-it move it was before the switch.
func TestOutletStillSpendsADoomedCommander8554(t *testing.T) {
	pos := issue7652Position(t, "judged-e4121da6-1613-s0")
	v := pos.Input.View
	var teysa, them string
	for _, c := range v.Battlefield.Cards {
		if c.Name == "Teysa Karlov" {
			teysa = c.InstanceID
		}
	}
	for _, s := range v.Seats {
		if s.ID != pos.Input.Seat.String() {
			them = s.ID
			break
		}
	}
	if teysa == "" || them == "" {
		t.Fatal("the window has no Teysa Karlov or no opponent")
	}
	remove := []string{"remove"}
	v.Stack = protocol.ZoneView{Kind: "stack", Count: 1, Cards: []protocol.CardView{{InstanceID: "mortify", Name: "Mortify",
		Owner: them, Controller: them, TypeLine: "Instant", Purpose: &protocol.PurposeView{Answers: &remove}}}}
	v.StackItems = []protocol.StackItemView{{ID: "mortify-item", Kind: "spell", Controller: them, SourceCardID: "mortify",
		Targets: []protocol.TargetRefView{{Kind: "card", ID: teysa}}}}
	pos.Input.View = v
	for _, cfg := range []heuristic.Config{heuristic.DefaultConfig(), func() heuristic.Config {
		c := heuristic.DefaultConfig()
		c.OutletChargesCommander = false
		return c
	}()} {
		d, err := heuristic.NewWithConfig(cfg).Decide(context.Background(), pos.Input)
		if err != nil {
			t.Fatal(err)
		}
		if label := pos.Input.Moves[d.Index].Label; !strings.Contains(label, "(sacrificing Teysa Karlov)") {
			t.Errorf("OutletChargesCommander=%v: with Mortify aimed at Teysa the bot chose %q, want her sacrificed in response", cfg.OutletChargesCommander, label)
		}
	}
}
