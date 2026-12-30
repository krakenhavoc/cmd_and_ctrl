package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// graveyard_count_test.go pins #9163's Config.PriceGraveyardCount
// (graveyard_count.go). Seed 24920005, dsc-death-toll in seat 3, turn 3,
// with an empty graveyard: Grim Flayer's surveil 3 showed Eternal Witness,
// a Forest and Demonic Covenant, four card types, and the bot kept all
// three on top.

func grimFlayer(id string) protocol.CardView {
	return creature(id, 0, "Grim Flayer", 2, 2, keywords("trample"), func(c *protocol.CardView) {
		c.TypeLine, c.ManaCost = "Creature — Human Warrior", "{B}{G}"
		c.Purpose = &protocol.PurposeView{GraveyardCount: &protocol.GraveyardCountView{CardTypes: 4, Power: 2, Toughness: 2}}
	})
}

// flayerSurveil is the turn-3 surveil 3 window, with one answer keeping
// everything and one binning everything, beside bf and a graveyard of gy.
func flayerSurveil(t *testing.T, bf []protocol.CardView, gy ...protocol.CardView) aiseat.Input {
	t.Helper()
	const choiceID = "choice-flayer-surveil"
	witness := creature(cardID(10), 0, "Eternal Witness", 2, 1, func(c *protocol.CardView) {
		c.TypeLine, c.ManaCost = "Creature — Human Shaman", "{1}{G}{G}"
	})
	forest := manaLand(cardID(11), 0, "Forest", "Basic Land — Forest", "{G}")
	covenant := protocol.CardView{InstanceID: cardID(12), Name: "Demonic Covenant", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Kindred Enchantment — Demon", ManaCost: "{4}{B}{B}", KnownByYou: true}
	ids := []string{cardID(10), cardID(11), cardID(12)}
	seat := newSeat(0)
	seat.Graveyard.Cards, seat.Graveyard.Count = gy, len(gy)
	v := newView([]protocol.PlayerView{seat, newSeat(1)},
		withBattlefield(bf...), withTurn(3, 0, "combat_damage"),
		withChoice(protocol.PendingChoiceView{
			ID: choiceID, Kind: "surveil", Chooser: seatID(0).String(), Count: 3,
			Reason: "Surveil 3", Options: []protocol.CardView{witness, forest, covenant},
		}))
	in := input(0, v)
	in.Moves = append(in.Moves,
		choiceMove(t, 0, choiceID, "keep all on top", map[string]any{"top_order": ids, "graveyard": []string{}}),
		choiceMove(t, 0, choiceID, "all to graveyard", map[string]any{"top_order": []string{}, "graveyard": ids}))
	return in
}

func flayerBoard(withFlayer bool) []protocol.CardView {
	bf := []protocol.CardView{land(cardID(100), 0), land(cardID(101), 0), land(cardID(102), 0)}
	if withFlayer {
		bf = append(bf, grimFlayer(cardID(110)))
	}
	return bf
}

// TestASurveilBinsWhatTurnsDeliriumOn: beside Grim Flayer, the three cards
// that close delirium go; switched off, and with no reader on the
// battlefield, they stay on top.
func TestASurveilBinsWhatTurnsDeliriumOn(t *testing.T) {
	in := flayerSurveil(t, flayerBoard(true))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "all to graveyard" {
		t.Errorf("chose %q, want the three binned for Grim Flayer's delirium", got)
	}
	off := heuristic.DefaultConfig()
	off.PriceGraveyardCount = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "keep all on top" {
		t.Errorf("PriceGraveyardCount off chose %q, want all kept as before", got)
	}
	control := flayerSurveil(t, flayerBoard(false))
	if got := chose(t, control, decide(t, heuristic.New(), control)); got != "keep all on top" {
		t.Errorf("with no reader chose %q, want all kept", got)
	}
}

// TestASurveilLeavesDeliriumAlreadyOn: with four card types already in the
// graveyard, the bin closes nothing and the cards stay.
func TestASurveilLeavesDeliriumAlreadyOn(t *testing.T) {
	gy := []protocol.CardView{
		{InstanceID: cardID(200), Name: "Swamp", TypeLine: "Basic Land — Swamp"},
		{InstanceID: cardID(201), Name: "Murder", TypeLine: "Instant"},
		{InstanceID: cardID(202), Name: "Sol Ring", TypeLine: "Artifact"},
		{InstanceID: cardID(203), Name: "Duress", TypeLine: "Sorcery"},
	}
	for i := range gy {
		gy[i].Owner, gy[i].Controller = seatID(0).String(), seatID(0).String()
	}
	in := flayerSurveil(t, flayerBoard(true), gy...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "keep all on top" {
		t.Errorf("with delirium on chose %q, want all kept", got)
	}
}
