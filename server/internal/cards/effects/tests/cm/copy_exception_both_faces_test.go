package testscm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// A copy effect's exception is part of the token's copiable values on both
// faces ("The token isn't legendary, and this exception is copiable", Helm
// of the Host's ruling), so nightfall does not undo it.

func typeLineOf(t *testing.T, g *game.Game, id uuid.UUID) (name, line string) {
	t.Helper()
	c, ok := effectstest.BattlefieldCard(g, id)
	if !ok {
		t.Fatalf("%s is not on the battlefield", id)
	}
	return c.Name, c.TypeLine
}

func tokenIDs(g *game.Game) []uuid.UUID {
	var out []uuid.UUID
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.IsToken() {
				out = append(out, c.InstanceID)
			}
		}
	})
	return out
}

// wantTwoTovolars turns day to night and back, and wants the commander and
// its nonlegendary copy both still there with nobody asked about them.
func wantTwoTovolars(t *testing.T, g *game.Game, commander uuid.UUID) {
	t.Helper()
	ids := tokenIDs(g)
	if len(ids) != 1 {
		t.Fatalf("tokens = %d, want the one copy", len(ids))
	}
	// Nobody casts a spell in seat 1's turn: it is night by seat 2's upkeep.
	effectstest.AdvanceToUpkeepOf(t, g, 2)
	effectstest.MonSettle(t, g)
	if !g.IsNight() {
		t.Fatalf("designation = %q, want night", effectstest.DnDesignation(g))
	}
	if name, line := typeLineOf(t, g, ids[0]); name != "Tovolar, the Midnight Scourge" || line != "Token Creature — Werewolf" {
		t.Errorf("the copy at night is %q, %q; want a nonlegendary Midnight Scourge", name, line)
	}
	if _, line := typeLineOf(t, g, commander); line != "Legendary Creature — Werewolf" {
		t.Errorf("the original at night is %q, want it legendary still", line)
	}
	for _, c := range g.PendingChoices {
		t.Errorf("a %s question is open; two Tovolars are legal while one isn't legendary", c.Kind)
	}
	g.WithWriteLock(func() { g.BecomeDayForEffect() })
	if _, line := typeLineOf(t, g, ids[0]); line != "Token Creature — Human Werewolf" {
		t.Errorf("the copy by day again is %q, want it nonlegendary still", line)
	}
}

func TestHelmOfTheHostsCopyOfADayboundCommanderIsNotLegendaryAtNight(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	p := g.Seats[0]
	tovolar := effectstest.ImportToBattlefield(t, g, effectstest.DnbWerewolf(effectstest.DnbTovolar).Row(), p)
	helm := effectstest.PushCatalogPermanent(g, p.ID, "Helm of the Host", "Legendary Artifact — Equipment", "83b43aba-bf9c-4da2-967d-9daa632e97d2", false)
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(p.ID, helm, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: tovolar}}}); err != nil {
		t.Fatalf("equip: %v", err)
	}
	effectstest.MonSettle(t, g)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.MonSettle(t, g)
	wantTwoTovolars(t, g, tovolar)
}

func TestDoubleMajorsCopyOfADayboundCommanderIsNotLegendaryAtNight(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	p := g.Seats[0]
	tovolar := effectstest.ImportAndCast(t, g, effectstest.DnbWerewolf(effectstest.DnbTovolar).Row(), p)
	effectstest.CastCatalogSpell(t, g, "Double Major", "Instant", "ece44a82-dcf0-4439-bdd9-a09c99a6f159", []game.TargetRef{{Kind: game.TargetCard, ID: tovolar}})
	effectstest.MonSettle(t, g)
	wantTwoTovolars(t, g, tovolar)
}

// Feldon's "except it's an artifact in addition to its other types" holds
// on the face the token enters on at night.
func TestFeldonsCopyIsAnArtifactOnItsNightFace(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	p := g.Seats[0]
	g.WithWriteLock(func() { g.DayNight.Designation = game.DesignationNight })
	card := effectstest.ImportToGraveyard(t, g, effectstest.FearfulVillagerRow(), p)
	feldon := effectstest.PushCatalogPermanent(g, p.ID, "Feldon of the Third Path", "Legendary Creature — Human Artificer", "be094704-5232-4b10-beeb-aa9bbfae063d", false)
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(p.ID, feldon, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: card}}}); err != nil {
		t.Fatalf("activate Feldon: %v", err)
	}
	effectstest.MonSettle(t, g)
	ids := tokenIDs(g)
	if len(ids) != 1 {
		t.Fatalf("tokens = %d, want 1", len(ids))
	}
	if name, line := typeLineOf(t, g, ids[0]); name != "Fearsome Werewolf" || line != "Token Artifact Creature — Werewolf" {
		t.Errorf("Feldon's copy at night is %q, %q; want an artifact Fearsome Werewolf", name, line)
	}
}
