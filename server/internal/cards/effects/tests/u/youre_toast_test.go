package testsu

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// youre_toast_test.go — You're Toast! (S82 GAP10 seam S10-21, #6479):
// "manifests bread", a face-down noncreature Food artifact with the Food
// ability that can't be turned face up.

const youreToastOracle = "c650d0ae-d63e-4647-89cb-360d853e9985"

func TestYoureToastIsRegisteredFull(t *testing.T) {
	effectstest.StdRegisteredFull(t, youreToastOracle, "You're Toast!")
}

// youreToastBread casts You're Toast! at an opponent's creature and has the
// opponent keep `keep` of their top two cards as bread.
func youreToastBread(t *testing.T) (g *game.Game, opp *game.Player, victim, bread, milled uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	_, opp, _ = effectstest.BlbB1Seats(g)
	victim = effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 2)
	ids := effectstest.SeedSearchLibrary(opp,
		game.Card{Name: "Bread Card", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2},
		game.Card{Name: "Crumb Card", TypeLine: "Instant"},
	)
	effectstest.CastCatalogSpell(t, g, "You're Toast!", "Instant", youreToastOracle, []game.TargetRef{{Kind: game.TargetCard, ID: victim}})
	for i := 0; i < 8 && effectstest.LatestChooseCardsFor(g, opp.ID) == nil; i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	pick := effectstest.LatestChooseCardsFor(g, opp.ID)
	if pick == nil {
		t.Fatal("the exiled permanent's controller was not asked which card to manifest as bread")
	}
	effectstest.AnswerChooseCards(t, g, opp.ID, ids[0])
	effectstest.PassPriorityAroundTable(t, g)
	return g, opp, victim, ids[0], ids[1]
}

func youreToastBreadOnBattlefield(g *game.Game, opp *game.Player) (game.Card, bool) {
	var out game.Card
	found := false
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.FaceDown && c.Controller == opp.ID {
				out, found = c, true
			}
		}
	})
	return out, found
}

func TestYoureToastExilesAndItsControllerManifestsBread(t *testing.T) {
	g, opp, victim, _, milled := youreToastBread(t)
	if g.Battlefield.Contains(victim) {
		t.Fatal("the target was not exiled")
	}
	if !opp.Graveyard.Contains(milled) {
		t.Error("the other card did not go to the graveyard")
	}
	c, ok := youreToastBreadOnBattlefield(g, opp)
	if !ok {
		t.Fatal("no face-down bread on the battlefield")
	}
	eff := c.Effective()
	if !slices.Contains(eff.Types, "Artifact") || slices.Contains(eff.Types, "Creature") || !slices.Contains(eff.Subtypes, "Food") {
		t.Errorf("bread is %v — %v, want a noncreature Food artifact", eff.Types, eff.Subtypes)
	}
	if eff.Name != "" {
		t.Errorf("bread is named %q, want no name", eff.Name)
	}
	if game.CanTurnFaceUpForEffect(c) || len(game.TurnFaceUpOffers(c)) != 0 {
		t.Error("bread can be turned face up")
	}
}

func TestYoureToastsBreadIsAFood(t *testing.T) {
	g, opp, _, _, _ := youreToastBread(t)
	c, ok := youreToastBreadOnBattlefield(g, opp)
	if !ok {
		t.Fatal("no bread")
	}
	life := opp.Life
	if err := g.ActivateCatalogAbility(opp.ID, c.InstanceID, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("the Food ability was activated without {2}")
	}
	effectstest.FloatMana(t, g, opp, "{C}{C}")
	if err := g.ActivateCatalogAbility(opp.ID, c.InstanceID, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate the Food ability: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life+3 {
		t.Errorf("life %d, want %d", opp.Life, life+3)
	}
	if g.Battlefield.Contains(c.InstanceID) {
		t.Error("the bread was not sacrificed")
	}
}
