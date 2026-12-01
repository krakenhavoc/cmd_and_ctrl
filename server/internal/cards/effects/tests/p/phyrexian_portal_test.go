package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// phyrexian_portal_test.go — Phyrexian Portal (#5634, S82 #5458): "target
// opponent looks at the top ten cards of your library and separates them
// into two face-down piles. Exile one of those piles. Search the other pile
// for a card, put it into your hand, then shuffle the rest of that pile into
// your library."

const portalOracle = "1a3ce329-ee48-4abc-b820-b43e9e68eae9"

func TestPhyrexianPortalIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(portalOracle)
	if !ok {
		t.Fatal("Phyrexian Portal is not registered")
	}
	if spec.Name != "Phyrexian Portal" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %v, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

func portalTable(t *testing.T, libSize int) (*game.Game, *game.Player, *game.Player, uuid.UUID, []uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	me.Library.Cards = nil
	var lib []uuid.UUID
	for i := 0; i < libSize; i++ {
		lib = append(lib, effectstest.B02TopOfLibrary(me, "Library Card", "Sorcery"))
	}
	portal := effectstest.B12Push(g, me.ID, "Phyrexian Portal", "Artifact", portalOracle, 0, 0)
	effectstest.FillPool(me, 3)
	return g, me, opp, portal, lib
}

func portalActivate(t *testing.T, g *game.Game, me, opp *game.Player, portal uuid.UUID) {
	t.Helper()
	if err := g.ActivateCatalogAbility(me.ID, portal, 0, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}},
	}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func portalChoice(g *game.Game, kind game.PendingChoiceKind, who uuid.UUID) *game.PendingChoice {
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == kind && c.Chooser == who {
			return c
		}
	}
	return nil
}

func TestPhyrexianPortalSplitsFaceDownExilesOnePileAndTakesFromTheOther(t *testing.T) {
	g, me, opp, portal, _ := portalTable(t, 12)
	portalActivate(t, g, me, opp, portal)

	split := portalChoice(g, game.PendingChoiceRevealPick, opp.ID)
	if split == nil || len(split.ChooseCards) != 10 {
		t.Fatalf("split prompt %+v: want the opponent separating ten cards", split)
	}
	for _, id := range split.ChooseCards {
		c, _ := g.LookupCardForEffect(id)
		if !c.KnownBy[opp.ID] || c.KnownBy[me.ID] {
			t.Fatal("only the opponent looks at the ten")
		}
	}
	small := split.ChooseCards[:3]
	big := split.ChooseCards[3:]
	if err := g.ResolveRevealPick(split.ID, opp.ID, small); err != nil {
		t.Fatalf("split: %v", err)
	}
	pick := portalChoice(g, game.PendingChoiceOptionPick, me.ID)
	if pick == nil || pick.PickOptions[0].Label != "Face-down pile 1 (3 cards)" {
		t.Fatalf("pile pick %+v: want two face-down piles", pick)
	}
	for _, id := range split.ChooseCards {
		c, _ := g.LookupCardForEffect(id)
		if c.KnownBy[me.ID] {
			t.Fatal("I saw a card before choosing the pile to exile")
		}
	}
	// Exile the seven-card pile; search the three.
	if err := g.ResolveOptionPick(pick.ID, me.ID, 1); err != nil {
		t.Fatalf("pick: %v", err)
	}
	for _, id := range big {
		if !g.Exile.Contains(id) {
			t.Fatal("the chosen pile was not exiled")
		}
	}
	take := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if take == nil || len(take.ChooseCards) != 3 || take.ChooseMin != 1 || take.ChooseMax != 1 {
		t.Fatalf("search prompt %+v: want one of the three", take)
	}
	got := take.ChooseCards[1]
	effectstest.AnswerChooseCards(t, g, me.ID, got)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(got) {
		t.Error("the searched card is not in hand")
	}
	for _, id := range small {
		if id != got && !me.Library.Contains(id) {
			t.Error("the rest of the searched pile is not in the library")
		}
	}
	if me.Library.Size() != 12-7-1 {
		t.Errorf("library %d, want %d", me.Library.Size(), 12-7-1)
	}
}

func TestPhyrexianPortalDoesNothingWithFewerThanTenCards(t *testing.T) {
	g, me, opp, portal, lib := portalTable(t, 9)
	portalActivate(t, g, me, opp, portal)
	if portalChoice(g, game.PendingChoiceRevealPick, opp.ID) != nil {
		t.Fatal("split with nine cards in the library")
	}
	for _, id := range lib {
		if !me.Library.Contains(id) {
			t.Fatal("a card left the library")
		}
	}
}

func TestPhyrexianPortalCannotTargetYourself(t *testing.T) {
	g, me, _, portal, _ := portalTable(t, 12)
	if err := g.ActivateCatalogAbility(me.ID, portal, 0, game.ActivateAbilityParams{
		Strict:  true,
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}},
	}); err == nil {
		t.Error("targeted myself: \"target opponent\"")
	}
}

func TestPhyrexianPortalNeedsThree(t *testing.T) {
	g, me, opp, portal, _ := portalTable(t, 12)
	me.ManaPool = game.ManaPool{}
	if err := g.ActivateCatalogAbility(me.ID, portal, 0, game.ActivateAbilityParams{
		Strict:  true,
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}},
	}); err == nil {
		t.Error("activated without {3}")
	}
}
