package legal_test

import (
	"encoding/json"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// blight_x_ability_test.go — S9-12: Blighted Nightmare's "Blight X, Return
// this enchantment to its owner's hand: Return target creature card with
// mana value X or less ..." is offered at an X no greater than the
// greatest toughness among the seat's creatures, naming a creature for
// the counters, and every move is one the engine accepts (#544).

func TestBlightedNightmareIsOfferedWithinItsBlightCeiling(t *testing.T) {
	g := newTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	clearHand(active)
	active.Graveyard.Cards = nil
	battlefieldCard(g, active, game.Card{Name: "Giant", TypeLine: "Creature — Giant", Power: 3, Toughness: 3})
	graveyardCard(active, game.Card{Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2})
	graveyardCard(active, game.Card{Name: "Dragon", TypeLine: "Creature — Dragon", ManaCost: "{4}{R}{R}", Power: 6, Toughness: 6})
	nightmare := battlefieldCard(g, active, game.Card{Name: "Blighted Nightmare", TypeLine: "Enchantment",
		OracleID: "00f06814-0419-4956-8003-c6a0b58ee330", ManaCost: "{2}{B}"})
	advanceTo(t, g, game.StepPrecombatMain)

	moves := movesOfKindFor(legal.EnumerateFor(g, active.ID), legal.KindActivate, nightmare)
	if len(moves) == 0 {
		t.Fatal("no Blighted Nightmare activation was offered")
	}
	for _, m := range moves {
		var p struct {
			XValue   int      `json:"x_value"`
			BlightID []string `json:"blight_ids"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil {
			t.Fatal(err)
		}
		if p.XValue > 3 {
			t.Errorf("offered X = %d above the greatest toughness 3", p.XValue)
		}
	}
	dispatchAll(t, g, active.ID, moves)
}
