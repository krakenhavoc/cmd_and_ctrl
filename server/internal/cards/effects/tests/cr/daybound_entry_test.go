package testscr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Brutal Cathar's and Tovolar's ruling (2021-09-24): "If it is night,
// permanents with daybound that enter the battlefield without being cast
// will enter with their nightbound faces up."

func dayboundTarget(id uuid.UUID) []game.TargetRef {
	return []game.TargetRef{{Kind: game.TargetCard, ID: id}}
}

// Feldon of the Third Path's token copy of Infestation Expert, made at
// night, is Infested Werewolf: its own enters trigger makes two Insects,
// and nothing transformed.
func TestATokenCopyOfADayboundCardEntersOnItsNightFace(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	p := g.Seats[0]
	g.WithWriteLock(func() { g.DayNight.Designation = game.DesignationNight })
	card := effectstest.ImportToGraveyard(t, g, effectstest.InfestationExpertRow(), p)
	feldon := effectstest.PushCatalogPermanent(g, p.ID, "Feldon of the Third Path", "Legendary Creature — Human Artificer", "be094704-5232-4b10-beeb-aa9bbfae063d", false)
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(p.ID, feldon, 0, game.ActivateAbilityParams{Targets: dayboundTarget(card)}); err != nil {
		t.Fatalf("activate Feldon: %v", err)
	}
	effectstest.MonSettle(t, g)
	if n, _ := effectstest.CountTokensNamed(g, p.ID, "Infested Werewolf"); n != 1 {
		t.Errorf("Infested Werewolf tokens = %d, want 1 (it is night)", n)
	}
	if n, _ := effectstest.CountTokensNamed(g, p.ID, "Insect"); n != 2 {
		t.Errorf("Insect tokens = %d, want 2 (the night face's enters trigger)", n)
	}
	if n := effectstest.CountKind(g, game.EventTransform); n != 0 {
		t.Errorf("transforms = %d, want 0: the token entered that way", n)
	}
}

// Two daybound cards put onto the battlefield together at night (Rise of
// the Dark Realms) each enter on the night face; neither transforms.
func TestDayboundCardsEnteringTogetherAtNightDoNotTransform(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	p := g.Seats[0]
	g.WithWriteLock(func() { g.DayNight.Designation = game.DesignationNight })
	effectstest.ImportToGraveyard(t, g, effectstest.InfestationExpertRow(), p)
	effectstest.ImportToGraveyard(t, g, effectstest.FearfulVillagerRow(), g.Seats[2])
	effectstest.CastCatalogSpell(t, g, "Rise of the Dark Realms", "Sorcery", "e5223a09-f732-4747-8914-e6546ab0ef4c", nil)
	effectstest.MonSettle(t, g)
	found := 0
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Name == "Infested Werewolf" || c.Name == "Fearsome Werewolf" {
				found++
			}
		}
	})
	if found != 2 {
		t.Errorf("night faces on the battlefield = %d, want 2", found)
	}
	if n := effectstest.CountKind(g, game.EventTransform); n != 0 {
		t.Errorf("transforms = %d, want 0: both entered that way", n)
	}
}
