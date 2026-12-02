package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d135_cards_test.go — Mystery Booster 2 playtest cards, gap batch d135
// (#5465). Every test plays the real catalog entry through the engine.

const oldD135LilianasContract = "150be0e9-a65f-4209-bdea-8cf4c691d217"

func TestOldD135CardsAreRegisteredAndWhole(t *testing.T) {
	for key, name := range map[string]string{
		oldD135LilianasContract:        "Liliana's Other Contract",
		oldD135LilianasContract + "#1": "Liliana's Undead Minion",
	} {
		spec, ok := effects.Lookup(key)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// oldD135Contract is the double-faced card as the deck importer builds it, front
// face up.
func oldD135Contract(owner uuid.UUID) game.Card {
	c := game.Card{
		InstanceID: uuid.New(), OracleID: oldD135LilianasContract, Layout: game.LayoutTransform,
		Owner: owner, Controller: owner,
		Faces: []game.Face{
			{Name: "Liliana's Other Contract", TypeLine: "Enchantment", ManaCost: "{4}{B}", Colors: []string{"B"}},
			{Name: "Liliana's Undead Minion", TypeLine: "Legendary Planeswalker — You", Colors: []string{"B"}, StartingLoyalty: 5},
		},
	}
	c.SetFace(0)
	return c
}

func oldD135Minion(g *game.Game, me uuid.UUID) (id uuid.UUID, ok bool) {
	for _, c := range g.Battlefield.Cards {
		if c.OracleID == oldD135LilianasContract && c.Controller == me && c.ActiveFace == 1 {
			return c.InstanceID, true
		}
	}
	return uuid.Nil, false
}

func TestOldD135ContractEntersDrawingThreeAndLosingThree(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.SeedLibrary(me, "A", "B", "C", "D")
	handBefore, lifeBefore := me.Hand.Size(), me.Life
	card := oldD135Contract(me.ID)
	me.Hand.PushTop(card)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, card.InstanceID); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size() - handBefore; got != 3 {
		// handBefore was read before the contract joined the hand: +1 for it,
		// +3 drawn, -1 as it was played.
		t.Errorf("hand grew by %d, want 3 (three drawn)", got)
	}
	if me.Life != lifeBefore-3 {
		t.Errorf("life %d, want %d", me.Life, lifeBefore-3)
	}
}

func TestOldD135AWouldBeLossReturnsTheContractTransformedAndTheMinionStopsTheLoss(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	card := oldD135Contract(me.ID)
	effectstest.PushBattlefieldCardWithTimestamp(g, card)
	g.WithWriteLock(func() { me.Life = -3 })
	g.RunStateChecksForTest()
	if me.Eliminated {
		t.Fatal("the player lost the game")
	}
	minion, ok := oldD135Minion(g, me.ID)
	if !ok {
		t.Fatal("the Contract did not return transformed under its owner's control")
	}
	if _, front := effectstest.BattlefieldCard(g, card.InstanceID); front {
		t.Error("the original object is still on the battlefield")
	}
	// The player is still at -3, and the Minion's "you can't lose the game" holds
	// it, on this check and on every later one.
	g.RunStateChecksForTest()
	g.RunStateChecksForTest()
	if me.Eliminated {
		t.Error("a player with Liliana's Undead Minion lost the game")
	}
	if got := effectstest.LoyaltyCount(g, minion); got != 5 {
		t.Errorf("loyalty %d, want 5", got)
	}
	// Once it is gone nothing stops the loss.
	g.WithWriteLock(func() { g.DestroyPermanentsForEffect([]uuid.UUID{minion}) })
	g.RunStateChecksForTest()
	if !me.Eliminated {
		t.Error("the player survived with no Contract and no Minion")
	}
}

func TestOldD135MinionPlusOneDrainsEachOpponent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	c := oldD135Contract(me.ID)
	c.SetFace(1)
	c.Counters = map[string]int{game.CounterLoyalty: 5}
	id := effectstest.PushBattlefieldCardWithTimestamp(g, c)
	effectstest.AdvanceToMain(t, g)
	before := make([]int, len(g.Seats))
	for i, s := range g.Seats {
		before[i] = s.Life
	}
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("+1: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for i, s := range g.Seats {
		want := before[i]
		if s.ID != me.ID {
			want--
		}
		if s.Life != want {
			t.Errorf("%s life %d, want %d", s.Name, s.Life, want)
		}
	}
}

func TestOldD135MinionMinusFourDestroysACreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	c := oldD135Contract(me.ID)
	c.SetFace(1)
	c.Counters = map[string]int{game.CounterLoyalty: 5}
	id := effectstest.PushBattlefieldCardWithTimestamp(g, c)
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	if err := g.ActivateCatalogAbility(me.ID, id, 1, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear)}); err != nil {
		t.Fatalf("-4: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.BattlefieldCard(g, bear); ok {
		t.Error("the targeted creature was not destroyed")
	}
}
