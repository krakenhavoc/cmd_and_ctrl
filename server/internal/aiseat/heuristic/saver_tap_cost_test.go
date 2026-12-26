package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// saver_tap_cost_test.go — #8518 (Config.TapCostKeepsSavers): a crew or
// other tap cost doesn't spend Mother of Runes' tap.

func saverTapCostOff() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.TapCostKeepsSavers = false })
}

// saverCrewTable is the bot's precombat main on round 8 with Mother of
// Runes, a 4/4 commander, an uncrewed 3/3 flying Vehicle with Crew 1 and
// `extra`, against one opponent at `life` with a 2/2.
func saverCrewTable(life int, extra ...protocol.CardView) protocol.GameView {
	veh := vehicle(cardID(1), 0, false)
	veh.ActivatedAbilities[0].CrewCost = 1
	veh.Power, veh.Toughness = 3, 3
	keywords("flying")(&veh)
	cmdr := creature(cardID(3), 0, "Commander", 4, 4, commander())
	board := append([]protocol.CardView{veh, motherOfRunes(cardID(2)), cmdr, creature(cardID(5), 1, "Bear", 2, 2)}, extra...)
	return newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(life))},
		withBattlefield(board...),
		withTurn(8, 0, "precombat_main"),
		withUpcoming("begin_combat", "declare_attackers", "declare_blockers", "combat_damage", "end_combat", "postcombat_main", "end", "cleanup"))
}

// At 40 life the crew with Mother of Runes is a 3/3 flier's hit for her
// save through the turn cycle; the bot keeps her. With the switch off it
// crewed for +0.60, as on develop.
func TestTheBotDoesNotCrewWithMotherOfRunes(t *testing.T) {
	v := saverCrewTable(40)
	moves := []legal.Move{passMove(0), crewMove(t, 0, cardID(1), cardID(2))}
	if i, why := decideOn(t, saverTapCostOff(), v, moves...); i != 1 {
		t.Fatalf("switch off: chose %d (%s); the test needs the crew develop made", i, why)
	}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i == 1 {
		t.Errorf("crewed with Mother of Runes at 40 life: %s", why)
	}
}

// Another creature that can crew does, in her place.
func TestTheBotCrewsWithAnotherCreatureInsteadOfMotherOfRunes(t *testing.T) {
	v := saverCrewTable(40, creature(cardID(4), 0, "Soldier", 1, 1))
	moves := []legal.Move{passMove(0), crewMove(t, 0, cardID(1), cardID(2)), crewMove(t, 0, cardID(1), cardID(4))}
	moves[2].Label = "Thopter Fabricator: Crew 2 (Soldier)"
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 2 {
		t.Errorf("chose %d (%s); want the crew with the Soldier", i, why)
	}
}

// At 3 life the crewed flier is the kill, and the kill is worth more
// than any save.
func TestTheBotCrewsWithMotherOfRunesForAKill(t *testing.T) {
	v := saverCrewTable(3)
	moves := []legal.Move{passMove(0), crewMove(t, 0, cardID(1), cardID(2))}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
		t.Errorf("defender at 3, dead to the crewed flier: chose %d (%s)", i, why)
	}
}

func TestTapCostKeepsSaversIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().TapCostKeepsSavers {
		t.Error("DefaultConfig: TapCostKeepsSavers off")
	}
	if heuristic.BaselineConfig().TapCostKeepsSavers {
		t.Error("BaselineConfig: TapCostKeepsSavers on")
	}
}
