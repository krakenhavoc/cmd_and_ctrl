package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Forbidden Orchard says "whenever YOU tap this land for mana". Under Piracy
// ("you may tap lands you don't control for mana") the caster taps it, not its
// controller, so its controller makes nobody a Spirit.
func TestForbiddenOrchardIgnoresAnotherPlayersTap(t *testing.T) {
	for _, mine := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.CastCatalogSpell(t, g, "Piracy", "Sorcery", effectstest.OracleByName("Piracy"), nil)
		effectstest.PassPriorityAroundTable(t, g)
		owner := opp
		if mine {
			owner = me
		}
		orchard := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: "Forbidden Orchard", TypeLine: "Land",
			OracleID: effectstest.OracleByName("Forbidden Orchard"), Owner: owner.ID, Controller: owner.ID,
		})
		effectstest.Settle(t, g)
		if err := g.ActivateManaAbility(me.ID, orchard, 0, game.ManaAbilityParams{Colors: []string{"R"}}); err != nil {
			t.Fatalf("tapping the Orchard (mine=%v): %v", mine, err)
		}
		asked := false
		g.ReadSnapshot(func() {
			for _, c := range g.PendingChoices {
				asked = asked || (c != nil && c.Source == orchard)
			}
			for _, it := range g.StackMeta {
				asked = asked || (it != nil && it.SourceCardID == orchard)
			}
		})
		if asked != mine {
			t.Errorf("I tapped the Orchard (mine=%v): its trigger fired = %v, want %v", mine, asked, mine)
		}
	}
}
