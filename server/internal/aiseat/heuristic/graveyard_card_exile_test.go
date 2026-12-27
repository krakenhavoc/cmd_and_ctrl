package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #8220 (bot122): Ghost Vacuum's "{T}: Exile target card from a
// graveyard." declared nothing, so cardTargetValue read the bot's own
// graveyard card as recursion: in seed 12212201 it exiled its own
// Deadeye Navigator at +9.45, and an opponent's Sheoldred was +0.90 like
// any card. Declared (effects.ExilesFromGraveyard), the pick is priced by
// what the exile takes away (graveyardExileValue).

func ghostVacuum(id string, declared bool) protocol.CardView {
	c := protocol.CardView{InstanceID: id, Name: "Ghost Vacuum", TypeLine: "Artifact", ManaCost: "{1}",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true}
	row := protocol.ActivatedAbilityView{Index: 0, Label: "{T}: Exile target card from a graveyard.", TapCost: true}
	if declared {
		a := []string{"graveyard"}
		row.Purpose = &protocol.PurposeView{Answers: &a, Targets: &[]protocol.TargetPurposeView{{Slot: 0, Exiles: true}}}
	}
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{row}
	return c
}

func TestGhostVacuumExilesTheOpponentsCardNotItsOwn(t *testing.T) {
	navigator := creature(cardID(20), 0, "Deadeye Navigator", 5, 5)
	navigator.ManaCost = "{4}{U}{U}"
	sheoldred := creature(cardID(30), 1, "Sheoldred, the Apocalypse", 4, 5)
	sheoldred.ManaCost = "{2}{B}{B}"
	for _, declared := range []bool{true, false} {
		vac := ghostVacuum(cardID(1), declared)
		v := newView([]protocol.PlayerView{newSeat(0, withGraveyard(navigator)), newSeat(1, withGraveyard(sheoldred)), newSeat(2), newSeat(3)},
			withBattlefield(append(manaLands(2, 0, 100), vac)...), withTurn(7, 0, "postcombat_main"))
		own := activate(t, 0, vac.InstanceID, "Ghost Vacuum targeting Deadeye Navigator",
			map[string]any{"targets": []map[string]string{{"kind": "card", "id": navigator.InstanceID}}})
		opp := activate(t, 0, vac.InstanceID, "Ghost Vacuum targeting Sheoldred, the Apocalypse",
			map[string]any{"targets": []map[string]string{{"kind": "card", "id": sheoldred.InstanceID}}})
		in := input(0, v, passMove(0), own, opp)
		got := chose(t, in, decide(t, heuristic.New(), in))
		switch {
		case declared && got != opp.Label:
			t.Errorf("declared: chose %q, want Sheoldred", got)
		case !declared && got != own.Label:
			t.Errorf("undeclared: chose %q; the test no longer shows the old own-graveyard pick", got)
		}
		if declared {
			if v := rankValue(t, heuristic.New(), in, own.Label); v >= 0 {
				t.Errorf("declared: exiling its own Deadeye Navigator scores %g, want below pass", v)
			}
		}
	}
}
