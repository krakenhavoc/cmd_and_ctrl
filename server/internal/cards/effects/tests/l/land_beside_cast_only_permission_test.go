package testsl

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// CR 305.1, CR 601.3: a land is played, not cast. A permission that only
// lets its holder CAST spells from the top of their library covers a land
// card and opens nothing for it, so it must not hide the permission beside
// it that lets the land be played, whichever of the two came first.
func TestALandOnTopIsPlayedBesideACastOnlyPermission(t *testing.T) {
	const (
		elsha       = "da339200-ed26-42e4-b24f-b96bc4daef7c"
		futureSight = "93a0e938-b916-47ec-9803-369e885e253c"
	)
	for _, order := range [][2]string{{elsha, futureSight}, {futureSight, elsha}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMainOf(t, g, 0)
		for _, oracle := range order {
			effectstest.PushCatalogPermanent(g, me.ID, "Library permission", "Enchantment", oracle, false)
		}
		land := effectstest.TopLibraryCard(me, "Wastes", "Basic Land")
		if !landPlayOffered(g, me.ID, land) {
			t.Errorf("%s first: the land on top is not offered as a play", order[0])
		}
		if err := g.CastSpell(me.ID, land, game.CastSpellParams{FromZone: "library"}); err != nil {
			t.Errorf("%s first: playing the land: %v", order[0], err)
		}
		if !g.Battlefield.Contains(land) || g.LandsPlayedThisTurnFor(me.ID) != 1 {
			t.Errorf("%s first: on battlefield %v, lands played %d", order[0], g.Battlefield.Contains(land), g.LandsPlayedThisTurnFor(me.ID))
		}
	}
}

// Elsha alone still plays no land.
func TestACastOnlyLibraryPermissionAlonePlaysNoLand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMainOf(t, g, 0)
	effectstest.PushCatalogPermanent(g, me.ID, "Elsha of the Infinite", "Legendary Creature — Djinn Monk", "da339200-ed26-42e4-b24f-b96bc4daef7c", false)
	land := effectstest.TopLibraryCard(me, "Wastes", "Basic Land")
	if landPlayOffered(g, me.ID, land) {
		t.Error("the land is offered as a play")
	}
	if err := g.CastSpell(me.ID, land, game.CastSpellParams{FromZone: "library"}); err == nil {
		t.Error("Elsha let a land be played")
	}
}

func landPlayOffered(g *game.Game, seat, card uuid.UUID) bool {
	for _, m := range legal.EnumerateFor(g, seat) {
		if m.Kind == legal.KindLand && m.Source == card {
			return true
		}
	}
	return false
}
