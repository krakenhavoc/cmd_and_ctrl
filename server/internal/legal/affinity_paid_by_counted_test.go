package legal_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// #6698, CR 601.2f: the total cost is locked in before mana abilities
// are activated. Junk Winder's affinity for tokens counts two Treasures,
// so it is offered at {3}{U}{U}; the auto-tapper pays with both of them,
// and CastSpell used to count the tokens again after the sacrifice and
// ask {5}{U}{U}. Emry, Lurker of the Loch and a Gold token were refused
// the same way on the precon tables.
func TestAffinityPaidWithTheTokensItCounts(t *testing.T) {
	g := newTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	clearHand(active)
	winder := handCard(active, game.Card{Name: "Junk Winder", TypeLine: "Creature — Serpent", ManaCost: "{5}{U}{U}", Power: 5, Toughness: 6, OracleID: "5b677e88-bcc9-4a55-9c89-8bbd0e2344dc"})
	battlefieldCard(g, active, basic("Island", "Island"))
	battlefieldCard(g, active, basic("Island", "Island"))
	battlefieldCard(g, active, basic("Plains", "Plains"))
	for i := 0; i < 2; i++ {
		battlefieldCard(g, active, game.Card{Name: "Treasure", TypeLine: "Token Artifact — Treasure", ManaAbilities: []game.ManaAbilityShape{{
			TapCost: true, SacrificeCost: true, Produced: "{W|U|B|R|G}", Label: "{T}, Sacrifice: Add one mana of any color",
		}}})
	}
	advanceTo(t, g, game.StepPrecombatMain)
	for _, m := range legal.EnumerateFor(g, active.ID) {
		if m.Source != winder || m.Type != legal.TypeCastSpell {
			continue
		}
		if m.Cost == nil || m.Cost.Mana != "{3}{U}{U}" {
			t.Fatalf("offered at %+v, want {3}{U}{U}", m.Cost)
		}
		if err := actions.Dispatch(g, actions.Action{Type: actions.Type(m.Type), Player: active.ID, Caller: active.ID, Params: m.Params}); err != nil {
			t.Fatalf("the offered cast must be one the engine accepts: %v", err)
		}
		if len(g.Stack.Cards) != 1 || g.Stack.Cards[0].InstanceID != winder {
			t.Fatalf("Junk Winder is not on the stack")
		}
		for _, c := range g.Battlefield.Cards {
			if c.Name == "Treasure" {
				t.Errorf("a Treasure is still on the battlefield: the plan needed both")
			}
		}
		return
	}
	t.Fatalf("no cast offered: %v", labels(legal.EnumerateFor(g, active.ID)))
}
