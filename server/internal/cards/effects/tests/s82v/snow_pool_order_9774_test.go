package testss82v

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// snow_pool_order_9774_test.go — #9774 (tap94). A Snow-Covered Island and
// an Island both float {U}. Brainstorm spends the Island's, whichever was
// tapped first, so the held {S} card is still castable.

const snowCoveredIslandOracle = "5b2460a5-6ae5-4cad-ba94-1a9e98e6e4c0"

func TestFloatingSnowManaIsKeptForAHeldSnowCard(t *testing.T) {
	for _, snowFirst := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		effectstest.AdvanceToMain(t, g)
		snow := effectstest.BlbB1Push(g, me.ID, "Snow-Covered Island", "Basic Snow Land — Island", snowCoveredIslandOracle, 0, 0)
		island := plainLand(g, me.ID, "Island")
		order := []uuid.UUID{snow, island}
		if !snowFirst {
			order = []uuid.UUID{island, snow}
		}
		for _, id := range order {
			if err := g.ActivateManaAbility(me.ID, id, 0, game.ManaAbilityParams{}); err != nil {
				t.Fatalf("tap for {U}: %v", err)
			}
		}
		held := effectstest.HandCardFull(me, "Snowy Instant", "Instant", "{S}", "", nil)
		brainstorm := effectstest.HandCardFull(me, "Brainstorm", "Instant", "{U}", "", []string{"U"})
		if err := g.CastSpell(me.ID, brainstorm, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
			t.Fatalf("snow first %v: Brainstorm: %v", snowFirst, err)
		}
		if err := g.CastSpell(me.ID, held, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
			t.Errorf("snow first %v: the held {S} card after Brainstorm: %v", snowFirst, err)
		}
	}
}
