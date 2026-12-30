package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_vinewall_9903_test.go — #9903 (bot291, seed 91201
// t5): Floriferous Vinewall's "look at the top six cards of your library.
// You may reveal a land card from among them and put it into your hand.
// Put the rest on the bottom of your library in a random order" was a
// closure, so every batch it was in asked "The game can't yet compare
// Floriferous Vinewall's trigger with the others". It now declares a look
// that may take a land: beside an item that touches no library it doesn't
// ask, and beside a draw from the same library it still does.

const t9903Vinewall = "26685121-ab1f-4366-840b-c5a80508cde6"

func TestFloriferousVinewallDeclaresItsLook(t *testing.T) {
	var kinds []game.FootprintKind
	for _, r := range game.CatalogTriggers(t9903Vinewall) {
		for _, s := range r.Footprint {
			kinds = append(kinds, s.Kind)
		}
	}
	if len(kinds) != 1 || kinds[0] != game.FootprintDigRevealToHand {
		t.Fatalf("footprint kinds %v, want one dig_reveal_to_hand", kinds)
	}
}

// t9903VinewallEnters puts the named permanent under me, a land among my
// top cards, and Floriferous Vinewall onto the battlefield, and returns
// the first order prompt.
func t9903VinewallEnters(t *testing.T, name, typeLine, oracle string) (*game.Game, *game.Player, *game.PendingChoice) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, name, typeLine, oracle, false)
	me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Vinewall Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
	effectstest.EnterFromHand(t, g, me.ID, "Floriferous Vinewall", "Creature — Plant Wall", t9903Vinewall)
	return g, me, effectstest.SettleUntilOrderPrompt(t, g)
}

// Soul Warden's life gain touches no library and shows no card, so the
// look's "may" can't depend on it.
func TestFloriferousVinewallBesideSoulWardenDoesNotAsk(t *testing.T) {
	g, me, first := t9903VinewallEnters(t, "Soul Warden", "Creature — Human Cleric", effectstest.B04SoulWardenOracle)
	if first != nil {
		t.Fatalf("Floriferous Vinewall beside Soul Warden asked: %q", first.TriggerOrderWhy)
	}
	life, hand := me.Life, len(me.Hand.Cards)
	took := false
	for i := 0; i < 64 && (len(g.PendingChoices) > 0 || !effectstest.StackFullyEmpty(g)); i++ {
		if len(g.PendingChoices) > 0 {
			c := g.PendingChoices[0]
			if c.Kind != game.PendingChoiceChooseCards || took {
				t.Fatalf("a %q prompt opened: %q", c.Kind, c.Reason)
			}
			if err := g.ResolveChooseCards(c.ID, me.ID, c.ChooseCards[:1]); err != nil {
				t.Fatalf("take: %v", err)
			}
			took = true
			continue
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass: %v", err)
		}
	}
	if !took {
		t.Fatal("Vinewall offered no land")
	}
	if got := len(me.Hand.Cards) - hand; got != 1 || me.Hand.Cards[len(me.Hand.Cards)-1].Name != "Vinewall Forest" {
		t.Errorf("took %d cards (last %q), want the Forest", got, me.Hand.Cards[len(me.Hand.Cards)-1].Name)
	}
	if me.Life != life+1 {
		t.Errorf("life %d, want %d: Soul Warden's gain", me.Life, life+1)
	}
}

// Guardian Project draws from the same library Vinewall looks at: drawn
// first, the top six are different cards. The batch still asks, and not
// because Vinewall is undescribed.
func TestFloriferousVinewallBesideADrawStillAsks(t *testing.T) {
	_, _, first := t9903VinewallEnters(t, "Guardian Project", "Enchantment", effectstest.B02GuardianProjectOracle)
	if first == nil {
		t.Fatal("Floriferous Vinewall beside Guardian Project's draw did not ask")
	}
	if strings.Contains(first.TriggerOrderWhy, "can't yet compare Floriferous Vinewall") {
		t.Errorf("asked because Vinewall is undescribed: %q", first.TriggerOrderWhy)
	}
}
