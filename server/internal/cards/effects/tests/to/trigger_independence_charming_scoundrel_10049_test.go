package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_charming_scoundrel_10049_test.go — #10049 (trig154's
// audit, 154002 T5): Charming Scoundrel's modal entry beside Purphoros's
// ping asked "can't yet compare Charming Scoundrel's trigger", because no
// bullet declared a step. The rummage is now a loot of one and the Treasure
// an ordinary token, so beside 2 damage to each opponent the order can't
// show. The Wicked Role bullet is still undescribed and still asks.

// t207ScoundrelEnters puts Purphoros, God of the Forge on my battlefield,
// then Charming Scoundrel enters from my hand, and answers its mode.
func t207ScoundrelEnters(t *testing.T, mode int, handCards int) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Purphoros, God of the Forge", "Legendary Enchantment Creature — God", effectstest.OracleByName("Purphoros, God of the Forge"), false)
	for i := 0; i < handCards; i++ {
		me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Spare Card", TypeLine: "Instant", Owner: me.ID, Controller: me.ID})
	}
	id := effectstest.EnterFromHand(t, g, me.ID, "Charming Scoundrel", "Creature — Human Rogue", effectstest.OracleByName("Charming Scoundrel"))
	c := effectstest.ModePickChoiceFor(g, me.ID)
	if c == nil {
		t.Fatalf("no mode pick for Charming Scoundrel; prompt %+v", effectstest.TriggerOrderPrompt(g))
	}
	effectstest.AnswerMode(t, g, c, me.ID, mode)
	return g, me, id
}

func t207OpponentsLife(g *game.Game) []int {
	var out []int
	for _, p := range g.Seats[1:] {
		out = append(out, p.Life)
	}
	return out
}

// The Treasure bullet beside Purphoros's ping: no order prompt; one
// Treasure, and each opponent takes 2.
func TestCharmingScoundrelTreasureBesidePurphorosDoesNotAsk10049(t *testing.T) {
	g, me, _ := t207ScoundrelEnters(t, 1, 0)
	before := t207OpponentsLife(g)
	if ch := effectstest.TriggerOrderPrompt(g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if got := effectstest.CountOnBattlefield(g, "Treasure", me.ID); got != 1 {
		t.Errorf("%d Treasures, want 1", got)
	}
	for i, l := range t207OpponentsLife(g) {
		if l != before[i]-2 {
			t.Errorf("opponent %d at %d, want %d", i+1, l, before[i]-2)
		}
	}
}

// The rummage bullet beside Purphoros's ping: its discard is a pick made
// as it resolves, from my hand, which the ping can't change. No order
// prompt; the only question is the discard.
func TestCharmingScoundrelRummageBesidePurphorosDoesNotAsk10049(t *testing.T) {
	g, me, _ := t207ScoundrelEnters(t, 0, 2)
	if ch := effectstest.TriggerOrderPrompt(g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	for i := 0; i < 16 && len(g.PendingChoices) == 0 && !effectstest.StackFullyEmpty(g); i++ {
		_ = g.PassPriority()
	}
	if len(g.PendingChoices) != 1 || g.PendingChoices[0].Chooser != me.ID || g.PendingChoices[0].PickThen != "choose-cards/charming-scoundrel-draw" {
		t.Fatalf("want the rummage's discard, got %+v", g.PendingChoices)
	}
}

// The Wicked Role bullet is undescribed: beside the ping it still asks.
func TestCharmingScoundrelWickedRoleBesidePurphorosStillAsks10049(t *testing.T) {
	g, _, _ := t207ScoundrelEnters(t, 2, 0)
	effectstest.AnswerFirstPickTarget(t, g)
	ch := effectstest.TriggerOrderPrompt(g)
	if ch == nil {
		t.Fatal("the Wicked Role bullet didn't ask for an order")
	}
}
