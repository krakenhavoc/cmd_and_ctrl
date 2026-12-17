package legal_test

import (
	"encoding/json"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// x_counted_ability_targets_test.go — #6760: Magus of the Candelabra's
// "{X}, {T}: Untap X target lands." was offered at the largest X its mana
// paid for with one target, and the engine refused every such move (the
// target count is X, CR 601.2c via 602.2b). Each offer must name exactly X
// lands, and every one must be accepted.

const magusOfTheCandelabraOracle = "30e58e88-ac99-4d32-b2fe-6d6cb6288af3"

func TestXTargetLandsAbilityOffersXTargets(t *testing.T) {
	g := newTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	clearHand(active)
	for i := 0; i < 3; i++ {
		battlefieldCard(g, active, basic("Forest", "Forest"))
	}
	battlefieldCard(g, active, game.Card{Name: "Island", TypeLine: "Basic Land — Island", Tapped: true})
	battlefieldCard(g, active, game.Card{Name: "Swamp", TypeLine: "Basic Land — Swamp", Tapped: true})
	magus := battlefieldCard(g, active, game.Card{Name: "Magus of the Candelabra", TypeLine: "Creature — Human Wizard",
		OracleID: magusOfTheCandelabraOracle, ManaCost: "{G}", Power: 1, Toughness: 2})
	advanceTo(t, g, game.StepPrecombatMain)

	moves := movesOfKindFor(legal.EnumerateFor(g, active.ID), legal.KindActivate, magus)
	if len(moves) == 0 {
		t.Fatal("no Magus of the Candelabra activation was offered")
	}
	seen := map[int]bool{}
	for _, m := range moves {
		var p struct {
			XValue  int               `json:"x_value"`
			Targets []json.RawMessage `json:"targets"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil {
			t.Fatal(err)
		}
		if len(p.Targets) != p.XValue {
			t.Errorf("%q: X = %d with %d targets, want X targets", m.Label, p.XValue, len(p.Targets))
		}
		seen[p.XValue] = true
	}
	// Three Forests pay at most X = 3; the Magus's own tap is free.
	for x := 1; x <= 3; x++ {
		if !seen[x] {
			t.Errorf("no offer at X = %d (offered %v)", x, seen)
		}
	}
	if seen[4] || seen[0] {
		t.Errorf("an offer outside 1..3: %v", seen)
	}
	dispatchAll(t, g, active.ID, moves)
}
