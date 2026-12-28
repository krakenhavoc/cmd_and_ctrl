package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// gain_control_no_duration_test.go: "Gain control of target creature" with
// no stated duration lasts until the end of the game (CR 611.2a), so the
// creature is still the caster's on the next turn.
func TestGainControlWithNoStatedDurationOutlastsTheTurn(t *testing.T) {
	for _, tc := range []struct {
		name, typeLine, oracle string
		sacrifice              bool
	}{
		{"Ritual of the Machine", "Sorcery", "bccd8298-e056-4b91-b090-408c75467b92", true},
		{"Govern the Guildless", "Sorcery", "a9a0605d-295a-47e6-9f49-3c82a7ef1e7b", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			bear := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Bear",
				TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Colors: []string{"G"}, Power: 2, Toughness: 2,
				Owner: opp.ID, Controller: opp.ID})
			effectstest.AdvanceToMain(t, g)
			spell := effectstest.PushCatalogHandCard(me, tc.name, tc.typeLine, tc.oracle)
			opts := game.CastSpellParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}}
			if tc.sacrifice {
				opts.SacrificeIDs = []uuid.UUID{effectstest.CtrlPushCreature(g, me.ID, "Fodder")}
			}
			if err := g.CastSpell(me.ID, spell, opts); err != nil {
				t.Fatalf("cast: %v", err)
			}
			effectstest.PassPriorityAroundTable(t, g)
			if got := effectstest.ControllerOf(t, g, bear); got != me.ID {
				t.Fatalf("the creature was not taken: controller %v", got)
			}
			effectstest.AdvanceToNextSeatsTurn(t, g)
			if got := effectstest.ControllerOf(t, g, bear); got != me.ID {
				t.Errorf("the creature went back to its owner at end of turn")
			}
		})
	}
}
