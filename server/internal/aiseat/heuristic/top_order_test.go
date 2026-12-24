package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestTheNextDrawIsALandOverAnUncastableCard (#6764,
// Config.LandOnTopOfUncastable) is judged-ea93e63b-810-s3's shape:
// Brainstorm puts an expensive card and the hand's only land back with four
// lands out. The {8} is also #7331's DrawFitsMana's, which prices a card
// three or more mana out of reach as a late land; the {6} is this rule's
// alone.
func TestTheNextDrawIsALandOverAnUncastableCard(t *testing.T) {
	order := func(cfg heuristic.Config, lands int, top protocol.CardView, held ...protocol.CardView) string {
		island := manaLand(cardID(2), 0, "Island", "Basic Land — Island", "{U}")
		top.KnownByYou = true
		v := newView([]protocol.PlayerView{newSeat(0, withHand(append(held, top, island)...)), newSeat(1)},
			withBattlefield(manaLands(lands, 0, 100)...),
			withTurn(5, 1, "end"),
			withChoice(protocol.PendingChoiceView{
				ID: "bs", Kind: "put_in_library", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
				Reason:    "Brainstorm — put two cards from your hand on top of your library — in what order? (the first is on top)",
				Placement: "top", Options: []protocol.CardView{top, island},
			}))
		in := input(0, v,
			choiceMove(t, 0, "bs", "spell first", map[string]any{"top_order": []string{top.InstanceID, island.InstanceID}, "bottom": []string{}}),
			choiceMove(t, 0, "bs", "land first", map[string]any{"top_order": []string{island.InstanceID, top.InstanceID}, "bottom": []string{}}),
		)
		return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
	}
	on, off := heuristic.DefaultConfig(), heuristic.DefaultConfig()
	off.LandOnTopOfUncastable = false
	big := creature(cardID(1), 0, "Dragon", 8, 8)
	big.ManaCost = "{8}"

	if got := order(on, 4, big); got != "land first" {
		t.Errorf("four lands, an {8} and the only land: %s, want the land drawn first", got)
	}
	near := creature(cardID(1), 0, "Giant", 6, 6)
	near.ManaCost = "{6}"
	if got := order(on, 4, near); got != "land first" {
		t.Errorf("four lands, a {6} and the only land: %s, want the land drawn first", got)
	}
	if got := order(off, 4, near); got != "spell first" {
		t.Errorf("back-out: %s, want the better card first, as before", got)
	}
	if got := order(on, 8, big); got != "spell first" {
		t.Errorf("with eight lands the {8} is castable next turn: %s, want it first", got)
	}
	spare := manaLand(cardID(3), 0, "Swamp", "Basic Land — Swamp", "{B}")
	if on, off := order(on, 4, big, spare), order(off, 4, big, spare); on != off {
		t.Errorf("with another land in hand the rule chose %s, want %s as before", on, off)
	}
}

func TestLandOnTopOfUncastableIsOffInTheBaseline(t *testing.T) {
	if heuristic.BaselineConfig().LandOnTopOfUncastable || !heuristic.DefaultConfig().LandOnTopOfUncastable {
		t.Error("want LandOnTopOfUncastable on in DefaultConfig and off in BaselineConfig")
	}
}
