package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/oracletext"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// trigger_order_suggest_swords_trig60_test.go — trig60: a creature with
// Sword of War and Peace and Sword of Feast and Famine connects. War and
// Peace's damage counts the player's hand as it resolves, so the
// suggestion resolves it before Feast and Famine's discard. Before, the
// suggestion kept the harvest order, 1 damage short.

const (
	trig60WarAndPeaceOracle    = "b10ad415-0aae-4d70-82e6-a4055a40cbe4"
	trig60FeastAndFamineOracle = "d0901053-6de0-46d0-9ee3-8d40510236c1"
)

func useTrig60SwordText(t *testing.T) {
	t.Helper()
	texts := map[string][2]string{
		trig60WarAndPeaceOracle: {"Sword of War and Peace", "Equipped creature gets +2/+2 and has protection from red and from white.\n" +
			"Whenever equipped creature deals combat damage to a player, Sword of War and Peace deals damage to that player equal to the number of cards in their hand and you gain 1 life for each card in your hand.\nEquip {2}"},
		trig60FeastAndFamineOracle: {"Sword of Feast and Famine", "Equipped creature gets +2/+2 and has protection from black and from green.\n" +
			"Whenever equipped creature deals combat damage to a player, that player discards a card and you untap all lands you control.\nEquip {2}"},
	}
	oracletext.SetSource(func(id uuid.UUID) (oracletext.Card, bool) {
		c, ok := texts[id.String()]
		if !ok {
			return oracletext.Card{}, false
		}
		return oracletext.Card{Name: c[0], Faces: []oracletext.Face{{Name: c[0], Text: c[1]}}}, true
	})
	t.Cleanup(func() { oracletext.SetSource(nil) })
}

// trig60SwordsConnect equips a 2/2 with both Swords, in the given
// order, attacks the next seat and passes to the order prompt.
func trig60SwordsConnect(t *testing.T, warFirst bool) (*game.Game, *game.PendingChoice, []string, []uuid.UUID) {
	t.Helper()
	useTrig60SwordText(t)
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	knight := effectstest.PushVanillaCreature(g, me.ID, "Knight", 2, 2)
	swords := [][2]string{{"Sword of War and Peace", trig60WarAndPeaceOracle}, {"Sword of Feast and Famine", trig60FeastAndFamineOracle}}
	if !warFirst {
		swords[0], swords[1] = swords[1], swords[0]
	}
	for _, s := range swords {
		effectstest.NcdAttach(t, g, effectstest.SeedEquipment(g, me.ID, s[0], s[1]), knight)
	}
	effectstest.DeclareAttack(t, g, opp.ID, knight)
	for i := 0; i < 20 && effectstest.TriggerOrderPrompt(g) == nil; i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass %d: %v", i, err)
		}
	}
	ch := effectstest.TriggerOrderPrompt(g)
	if ch == nil {
		t.Fatal("the Swords' triggers did not ask for an order")
	}
	v := protocol.ViewOfGame(g)
	labels := map[string]string{}
	for _, it := range v.PendingTriggers {
		if it.AbilityText == "" {
			t.Fatalf("%q carries no printed text: the test reads nothing", it.Label)
		}
		labels[it.ID] = it.Label
	}
	for _, c := range v.PendingChoices {
		if c.ID != ch.ID.String() {
			continue
		}
		var names []string
		var ids []uuid.UUID
		for _, id := range c.TriggerOrderSuggested {
			names = append(names, labels[id])
			ids = append(ids, uuid.MustParse(id))
		}
		return g, ch, names, ids
	}
	t.Fatal("the order prompt is not in the view")
	return nil, nil, nil, nil
}

func trig60ResolveOrder(t *testing.T, g *game.Game, ch *game.PendingChoice, order []uuid.UUID) {
	t.Helper()
	if err := g.ResolveTriggerOrder(ch.ID, ch.Chooser, order); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 32; i++ {
		if c := effectstest.TriggerOrderPrompt(g); c != nil {
			t.Fatalf("another order prompt: %q", c.TriggerOrderWhy)
		}
		if c := trig60DiscardPrompt(g); c != nil {
			// The player discards the first card offered.
			if err := g.ResolveChooseCards(c.ID, c.Chooser, c.ChooseCards[:1]); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			return
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass %d: %v", i, err)
		}
	}
}

func trig60DiscardPrompt(g *game.Game) *game.PendingChoice {
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceChooseCards && len(c.ChooseCards) > 0 {
			return c
		}
	}
	return nil
}

func TestTheSuggestionResolvesWarAndPeaceBeforeFeastAndFaminesDiscard(t *testing.T) {
	for _, warFirst := range []bool{true, false} {
		g, ch, names, order := trig60SwordsConnect(t, warFirst)
		if len(names) != 2 || names[0] != "Sword of War and Peace — damage to that player equal to the cards in their hand, and you gain 1 life for each card in your hand" {
			t.Fatalf("attached War and Peace first %v: suggested %q, want War and Peace first", warFirst, names)
		}
		opp := g.Seats[1]
		hand, life := len(opp.Hand.Cards), opp.Life
		trig60ResolveOrder(t, g, ch, order)
		if opp.Life != life-hand {
			t.Errorf("attached War and Peace first %v: life %d → %d, want %d damage, one per card before the discard", warFirst, life, opp.Life, hand)
		}
		if len(opp.Hand.Cards) != hand-1 {
			t.Errorf("hand %d → %d, want one discard", hand, len(opp.Hand.Cards))
		}
	}
}

// The order the suggestion replaces: the discard first is 1 damage fewer.
func TestFeastAndFamineBeforeWarAndPeaceIsOneDamageFewer(t *testing.T) {
	g, ch, names, order := trig60SwordsConnect(t, true)
	if names[0] != "Sword of Feast and Famine — discard, untap your lands" {
		order = []uuid.UUID{order[1], order[0]}
	}
	opp := g.Seats[1]
	hand, life := len(opp.Hand.Cards), opp.Life
	trig60ResolveOrder(t, g, ch, order)
	if opp.Life != life-(hand-1) {
		t.Errorf("life %d → %d, want %d damage", life, opp.Life, hand-1)
	}
}
