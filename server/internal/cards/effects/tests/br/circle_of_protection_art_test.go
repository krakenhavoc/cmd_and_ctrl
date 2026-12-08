package testsbr

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// circle_of_protection_art_test.go — S82 seam S8-35 (#6479): the artist
// chosen as Circle of Protection: Art enters narrows its source prompt to
// sources with art by that artist, and the shield prevents that source's
// next damage once.

const copArtOracle = "d2b40c9a-e68a-415a-8112-b316b5be057b"

func TestCircleOfProtectionArtShieldsAgainstASourceWithArtByTheArtist(t *testing.T) {
	spec, ok := effects.Lookup(copArtOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec: %+v", spec)
	}
	effectstest.InstallArtists(t, "Rebecca Guay", "Mark Tedin")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	guay := effectstest.PushArtCreature(g, opp.ID, "Guay Elf", "Rebecca Guay", 3, 3)
	tedin := effectstest.PushArtCreature(g, opp.ID, "Tedin Bear", "Mark Tedin", 3, 3)

	circle := effectstest.CastCatalogSpell(t, g, "Circle of Protection: Art", "Enchantment", copArtOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerWord(t, g, me.ID, "Rebecca Guay")

	effectstest.FillPoolColored(me, "W", 2)
	if err := g.ActivateCatalogAbility(me.ID, circle, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.LatestChoiceOfKind(g, game.PendingChoiceChooseSource)
	if pick == nil {
		t.Fatal("no choose_source prompt")
	}
	if !slices.Contains(pick.ChooseCards, guay) || slices.Contains(pick.ChooseCards, tedin) {
		t.Fatalf("candidates %v: want the Guay source and not the Tedin one", pick.ChooseCards)
	}
	if err := g.ResolveChooseSource(pick.ID, me.ID, []uuid.UUID{guay}); err != nil {
		t.Fatalf("choose: %v", err)
	}
	start := effectstest.LifeOf(g, me.ID)
	effectstest.P2Ping(t, g, tedin, me.ID, 1)
	effectstest.P2Ping(t, g, guay, me.ID, 3)
	if got := start - effectstest.LifeOf(g, me.ID); got != 1 {
		t.Fatalf("lost %d life, want 1 (the Guay damage prevented)", got)
	}
	effectstest.P2Ping(t, g, guay, me.ID, 2)
	if got := start - effectstest.LifeOf(g, me.ID); got != 3 {
		t.Errorf("lost %d life, want 3 (the shield is used up)", got)
	}

	effectstest.FillPoolColored(me, "W", 2)
	if err := g.ActivateCatalogAbility(me.ID, circle, 1, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate the return: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.HandCardNamed(me, "Circle of Protection: Art"); !ok {
		t.Error("the Circle did not return to its owner's hand")
	}
}
