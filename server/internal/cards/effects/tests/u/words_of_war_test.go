package testsu

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const wordsOfWarOracle = "76d6d4cc-607f-4a33-a964-a38b5dbfe710"

func TestWordsOfWarIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(wordsOfWarOracle)
	if !ok || spec.Name != "Words of War" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec = %+v, %v", spec, ok)
	}
}

// wordsOfWarTable puts Words of War under the active seat, activates it
// once and resolves the activation.
func wordsOfWarTable(t *testing.T, activations int) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	words := effectstest.PushCatalogPermanent(g, me.ID, "Words of War", "Enchantment", wordsOfWarOracle, false)
	effectstest.StockLibraryFor(g, me, 10)
	effectstest.AdvanceToMain(t, g)
	for i := 0; i < activations; i++ {
		effectstest.ApaMana(me, "C")
		if err := g.ActivateCatalogAbility(me.ID, words, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	return g, me, opp, words
}

// answerWordsOfWarKind answers "a player or a permanent" with the option
// whose label is `label`.
func answerWordsOfWarKind(t *testing.T, g *game.Game, me uuid.UUID, label string) {
	t.Helper()
	c := effectstest.LatestOptionPickFor(g, me)
	if c == nil {
		t.Fatalf("no option pick: %+v", g.PendingChoices)
	}
	for i, o := range c.PickOptions {
		if o.Label == label {
			if err := g.ResolveOptionPick(c.ID, me, i); err != nil {
				t.Fatal(err)
			}
			return
		}
	}
	t.Fatalf("no option %q among %+v", label, c.PickOptions)
}

// The next draw is replaced: the controller picks a player and that
// player is dealt 2 damage; no card is drawn.
func TestWordsOfWarDamagesAPlayerInsteadOfDrawing(t *testing.T) {
	g, me, opp, _ := wordsOfWarTable(t, 1)
	effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	hand, life := effectstest.HandSize(me), opp.Life
	g.WithWriteLock(func() { _ = g.DrawNForEffect(me.ID, 1) })
	answerWordsOfWarKind(t, g, me.ID, "A player")
	c := effectstest.LatestOptionPickFor(g, me.ID)
	if c == nil {
		t.Fatal("no choose-player prompt")
	}
	idx := -1
	for i, o := range c.PickOptions {
		if o.Player == opp.ID {
			idx = i
		}
	}
	if idx < 0 {
		t.Fatalf("the opponent is not offered: %+v", c.PickOptions)
	}
	if err := g.ResolveOptionPick(c.ID, me.ID, idx); err != nil {
		t.Fatal(err)
	}
	g.RunStateChecksForTest()
	if opp.Life != life-2 {
		t.Errorf("opponent life %d, want %d", opp.Life, life-2)
	}
	if effectstest.HandSize(me) != hand {
		t.Errorf("hand %d, want %d: the draw was replaced", effectstest.HandSize(me), hand)
	}
}

// "Draw two cards" with one replacement: the first draw becomes 2 damage
// to a creature, the second is drawn.
func TestWordsOfWarReplacesOneDrawOfTwo(t *testing.T) {
	g, me, opp, _ := wordsOfWarTable(t, 1)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 3)
	hand := effectstest.HandSize(me)
	g.WithWriteLock(func() { _ = g.DrawNForEffect(me.ID, 2) })
	answerWordsOfWarKind(t, g, me.ID, "A creature, planeswalker or battle")
	pick := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceChooseCards, me.ID)
	if pick == nil {
		t.Fatal("no permanent pick")
	}
	if err := g.ResolveChooseCards(pick.ID, me.ID, []uuid.UUID{bear}); err != nil {
		t.Fatal(err)
	}
	g.RunStateChecksForTest()
	if got := effectstest.DamageMarkedOn(g, bear); got != 2 {
		t.Errorf("the creature has %d damage, want 2", got)
	}
	if effectstest.HandSize(me) != hand+1 {
		t.Errorf("hand %d, want %d: the second draw happens", effectstest.HandSize(me), hand+1)
	}
	// Spent: the next draw is a draw.
	g.WithWriteLock(func() { _ = g.DrawNForEffect(me.ID, 1) })
	if effectstest.HandSize(me) != hand+2 || len(g.PendingChoices) != 0 {
		t.Errorf("hand %d with %d prompts, want %d and none: the replacement was spent", effectstest.HandSize(me), len(g.PendingChoices), hand+2)
	}
}

// A hexproof creature an opponent controls is not a legal target, and
// with only players to target no kind is asked.
func TestWordsOfWarRespectsHexproof(t *testing.T) {
	g, me, opp, _ := wordsOfWarTable(t, 1)
	shy := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Shy", TypeLine: "Creature — Elf",
		Power: 1, Toughness: 1, Keywords: []string{"hexproof"}, Owner: opp.ID, Controller: opp.ID})
	g.WithWriteLock(func() { _ = g.DrawNForEffect(me.ID, 1) })
	if pick := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceChooseCards, me.ID); pick != nil {
		t.Fatalf("a permanent pick was asked with only a hexproof creature: %+v", pick.ChooseCards)
	}
	c := effectstest.LatestOptionPickFor(g, me.ID)
	if c == nil {
		t.Fatal("no choose-player prompt")
	}
	for _, o := range c.PickOptions {
		if o.Label == "A player" || o.Player == uuid.Nil {
			t.Fatalf("the kind was asked though only players are legal: %+v", c.PickOptions)
		}
	}
	_ = shy
}
