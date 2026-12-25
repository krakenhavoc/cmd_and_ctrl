package testscm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// copy_first_616_1c_test.go pins the CR 616.1c tier: "If any of the
// replacement and/or prevention effects would cause an object to become a
// copy of another object as it enters the battlefield, one of them must be
// chosen." A Clone's copy is applied before Authority of the Consuls or
// Kismet, so the affected player is never asked to order them, and every
// other effect is gathered again against the copy (CR 614.12, 616.1f).

func noReplacementOrderPrompt(t *testing.T, g *game.Game) {
	t.Helper()
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceReplacementOrder {
			t.Fatalf("asked to order %d effects against the copy (CR 616.1c applies the copy first)", len(c.ReplacementEffectIDs))
		}
	}
}

// resolveCopyFirst passes priority until the copy picker opens, failing
// if an order prompt opens first, answers it with pick and settles.
func resolveCopyFirst(t *testing.T, g *game.Game, pick uuid.UUID) {
	t.Helper()
	for i := 0; i < 32; i++ {
		noReplacementOrderPrompt(t, g)
		if c := effectstest.CopyPrompt(g); c != nil {
			if err := g.ResolveCopyTarget(c.ID, c.Chooser, pick); err != nil {
				t.Fatalf("ResolveCopyTarget: %v", err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			return
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	t.Fatal("the stack never settled")
}

// TestMetamorphCopyingACreatureStillEntersTappedUnderAuthority: the copy
// comes first, and Authority of the Consuls, gathered again, still taps
// the creature it became. (A copy of an artifact entering tapped as well
// is #8183: Authority reads the card on the stack.)
func TestMetamorphCopyingACreatureStillEntersTappedUnderAuthority(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	active := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.PushPermanentForTest(g, opp.ID, "Authority of the Consuls", effectstest.AuthorityOfTheConsulsOracle, "Enchantment")
	bears := effectstest.SeedCopyableCreature(g, active.ID, "Grizzly Bears", "Creature — Bear", 2, 2)

	id := effectstest.CastCatalogSpell(t, g, "Phyrexian Metamorph",
		"Artifact Creature — Phyrexian Shapeshifter", effectstest.OracleMetamorph, nil)
	resolveCopyFirst(t, g, bears)

	got := effectstest.CopyBattlefieldCard(t, g, id)
	if got.Name != "Grizzly Bears" {
		t.Fatalf("name = %q, want the copy to have landed", got.Name)
	}
	if !got.Tapped {
		t.Error("the creature copy entered untapped under Authority of the Consuls")
	}
}

// TestCloneUnderKismetIsNotAnOrderPrompt: Kismet applies to the copy as
// it applies to the Clone, so the old prompt had one answer as well as
// breaking CR 616.1c.
func TestCloneUnderKismetIsNotAnOrderPrompt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	active := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.PushPermanentForTest(g, opp.ID, "Kismet", effectstest.KismetOracle, "Enchantment")
	bears := effectstest.SeedCopyableCreature(g, active.ID, "Grizzly Bears", "Creature — Bear", 2, 2)

	id := effectstest.CastCatalogSpell(t, g, "Clone", "Creature — Shapeshifter", effectstest.OracleClone, nil)
	resolveCopyFirst(t, g, bears)

	got := effectstest.CopyBattlefieldCard(t, g, id)
	if got.Name != "Grizzly Bears" || !got.Tapped {
		t.Errorf("got %q tapped=%v, want a tapped Grizzly Bears", got.Name, got.Tapped)
	}
}
