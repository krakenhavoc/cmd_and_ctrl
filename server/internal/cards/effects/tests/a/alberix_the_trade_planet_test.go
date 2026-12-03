package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// alberix_the_trade_planet_test.go — #5465: planet resources and Trade
// Routes.

const oracleAlberix = "69c8ec4d-d720-4607-abce-9d241ad3b00a"

// alberixResources are the cards exiled with the permanent.
func alberixResources(g *game.Game, id uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	g.WithWriteLock(func() {
		c := effectstest.FindBattlefieldCardByID(g, id)
		if c == nil {
			return
		}
		for _, r := range g.ExiledWithForEffect(game.PermissionCardRef{ID: id, Epoch: c.ObjectEpoch}) {
			out = append(out, r.InstanceID)
		}
	})
	return out
}

// alberixTable casts Alberix for the active seat and resolves its planet
// trigger, then walks to that seat's next precombat main phase, where
// Trade Routes asks for its mode.
func alberixTable(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	library := me.Library.Size()
	id := effectstest.CastCatalogSpell(t, g, "Alberix, the Trade Planet", "World Enchantment", oracleAlberix, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	res := alberixResources(g, id)
	if len(res) != 5 {
		t.Fatalf("Alberix has %d resources, want the top five cards of the library", len(res))
	}
	if me.Library.Size() != library-5 {
		t.Fatalf("library %d → %d, want five fewer", library, me.Library.Size())
	}
	for _, r := range res {
		if !g.Exile.Contains(r) {
			t.Fatalf("resource %s is not in exile", r)
		}
	}
	seat := g.Turn.ActiveSeat
	effectstest.AdvanceToPrecombatMainOf(t, g, (seat+1)%len(g.Seats))
	effectstest.AdvanceToPrecombatMainOf(t, g, seat)
	return g, me, id
}

func alberixPickMode(t *testing.T, g *game.Game, me *game.Player, mode int) {
	t.Helper()
	pick := effectstest.LatestChoiceOfKind(g, game.PendingChoiceModePick)
	if pick == nil {
		t.Fatal("Trade Routes asked for no mode at the precombat main phase")
	}
	if err := g.ResolveModePick(pick.ID, me.ID, []int{mode}); err != nil {
		t.Fatalf("ResolveModePick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

// TestAlberixExilesTheTopCardAsAResource — the second bullet adds the top
// card of the library to the resources.
func TestAlberixExilesTheTopCardAsAResource(t *testing.T) {
	g, me, id := alberixTable(t)
	top := me.Library.Cards[len(me.Library.Cards)-1].InstanceID
	alberixPickMode(t, g, me, 1)
	res := alberixResources(g, id)
	if len(res) != 6 {
		t.Fatalf("Alberix has %d resources, want 6", len(res))
	}
	found := false
	for _, r := range res {
		found = found || r == top
	}
	if !found {
		t.Fatal("the library's top card is not among the resources")
	}
}

// TestAlberixDiscardsThenPutsTwoResourcesIntoHand — the first bullet:
// discard a card, then two resources of the controller's choice go to hand.
func TestAlberixDiscardsThenPutsTwoResourcesIntoHand(t *testing.T) {
	g, me, id := alberixTable(t)
	res := alberixResources(g, id)
	alberixPickMode(t, g, me, 0)
	if me.Hand.Size() == 0 {
		t.Fatal("the test needs a card in hand")
	}
	hand := me.Hand.Size()
	effectstest.DiscardFromHand(t, g, me.ID)
	pick := effectstest.LatestChoiceOfKind(g, game.PendingChoiceChooseCards)
	if pick == nil || pick.ChooseMin != 2 || pick.ChooseMax != 2 || len(pick.ChooseCards) != 5 {
		t.Fatalf("resource pick = %+v; want two of the five resources", pick)
	}
	if err := g.ResolveChooseCards(pick.ID, me.ID, []uuid.UUID{res[0], res[1]}); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	if got := me.Hand.Size(); got != hand+1 {
		t.Fatalf("hand %d → %d, want one discarded and two resources gained", hand, got)
	}
	for _, r := range res[:2] {
		if !me.Hand.Contains(r) {
			t.Fatalf("resource %s is not in its owner's hand", r)
		}
	}
	if got := len(alberixResources(g, id)); got != 3 {
		t.Fatalf("Alberix has %d resources left, want 3", got)
	}
}

// TestAlberixWithNoCardToDiscardGivesNothing — "If you do": an empty hand
// discards nothing, and no resource moves.
func TestAlberixWithNoCardToDiscardGivesNothing(t *testing.T) {
	g, me, id := alberixTable(t)
	g.WithWriteLock(func() {
		for len(me.Hand.Cards) > 0 {
			c, _ := me.Hand.PopTop()
			me.Graveyard.PushTop(c)
		}
	})
	alberixPickMode(t, g, me, 0)
	if effectstest.LatestChoiceOfKind(g, game.PendingChoiceChooseCards) != nil {
		t.Fatal("a resource pick opened with nothing discarded")
	}
	if got := len(alberixResources(g, id)); got != 5 || me.Hand.Size() != 0 {
		t.Fatalf("resources %d, hand %d; want 5 and 0", got, me.Hand.Size())
	}
}
