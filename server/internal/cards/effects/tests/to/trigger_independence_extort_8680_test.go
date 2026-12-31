package teststo

import (
	"errors"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_extort_8680_test.go — #8680 (data124, seed 12240203
// round 18): extort ("Whenever you cast a spell, you may pay {W/B}. If you
// do, each opponent loses 1 life and you gain that much life", CR 702.101a)
// was a closure, so Life Insurance's extort asked "The game can't yet
// compare Life Insurance's trigger with the others" beside every other cast
// trigger. It is now a declared "you may pay" whose paid half is the drain.

func t8680Table(t *testing.T, cards ...[2]string) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.ToMain(t, g)
	for _, c := range cards {
		pushUpkeepCard(t, g, me, c[0], c[1])
	}
	return g, me
}

// t8680CastFirstPrompt casts a {1} sorcery and returns the batch's order
// prompt, or nil when it went on with none (the extort payment's own
// question is not an order prompt).
func t8680CastFirstPrompt(t *testing.T, g *game.Game, me *game.Player) *game.PendingChoice {
	t.Helper()
	if err := effectstest.SocB19CastWithPool(g, me, game.Card{Name: "Spell", TypeLine: "Sorcery", ManaCost: "{1}"}, "W", 1, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	for i := 0; i < 16; i++ {
		if c := effectstest.TriggerOrderPrompt(g); c != nil {
			return c
		}
		if len(g.PendingChoices) > 0 || len(g.PendingTriggers) == 0 && len(g.StackMeta) > 1 {
			return nil
		}
		if err := g.PassPriority(); err != nil && !errors.Is(err, game.ErrChoicePending) {
			t.Fatalf("pass: %v", err)
		}
	}
	return nil
}

var (
	t8680LifeInsurance = [2]string{"Life Insurance", "Enchantment"}
	t8680Swiftspear    = [2]string{"Monastery Swiftspear", "Creature — Human Monk"}
	t8680Guttersnipe   = [2]string{"Guttersnipe", "Creature — Goblin Shaman"}
	t8680Archmage      = [2]string{"Archmage of Runes", "Creature — Giant Wizard"}
)

// Extort beside prowess and Guttersnipe's ping: the payment is decided on
// what everyone sees, and the drain and the ping touch only life totals,
// which neither reads.
func TestExtortBesideProwessAndAPingDoesNotAsk(t *testing.T) {
	g, me := t8680Table(t, t8680LifeInsurance, t8680Swiftspear, t8680Guttersnipe)
	if c := t8680CastFirstPrompt(t, g, me); c != nil {
		t.Fatalf("the batch asked: %q", c.TriggerOrderWhy)
	}
}

// Archmage of Runes draws a card: resolved first, it shows the extorting
// player a card before they decide to pay, so the order shows.
func TestExtortStillAsksBesideADraw(t *testing.T) {
	g, me := t8680Table(t, t8680LifeInsurance, t8680Archmage)
	c := t8680CastFirstPrompt(t, g, me)
	if c == nil {
		t.Fatal("no prompt beside Archmage of Runes, want one")
	}
	if strings.Contains(c.TriggerOrderWhy, "can't yet compare") {
		t.Errorf("asked because a row is undescribed: %q", c.TriggerOrderWhy)
	}
}

// Two extorts are one offer queued twice to one player (#10333): the
// first payment can leave the second unpayable, but whichever goes first
// the player answers the same offer with the same mana, so every order
// ends in the same game. Copies of one source-blind ability (ADR 0018's
// #1968 amendment) don't ask.
func TestTwoExtortsDoNotAsk(t *testing.T) {
	g, me := t8680Table(t, t8680LifeInsurance, t8680LifeInsurance)
	if c := t8680CastFirstPrompt(t, g, me); c != nil {
		t.Fatalf("two extorts asked: %q", c.TriggerOrderWhy)
	}
}

// #8680 (data124, seed 12240603 rounds 9–10): Theater of Horrors' "At the
// beginning of your upkeep, exile the top card of your library" was a
// closure. It is now a declared exile of the top card, linked to the
// Theater, whose own static lets its controller play it.
func TestTheaterOfHorrorsBesideBitterblossomDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	pushUpkeepCard(t, g, me, "Theater of Horrors", "Enchantment")
	pushUpkeepCard(t, g, me, "Bitterblossom", "Kindred Enchantment — Faerie")
	toMyNextUpkeep(t, g)
	top, err := me.Library.Top()
	if err != nil {
		t.Fatalf("library: %v", err)
	}
	if ch := upkeepOrderPrompt(t, g); ch != nil {
		t.Fatalf("a trigger-order prompt opened (why %q)", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	var exiled bool
	for _, c := range g.Exile.Cards {
		if c.InstanceID == top.InstanceID {
			exiled = c.ExiledWith.ID != [16]byte{}
		}
	}
	if !exiled {
		t.Error("the top card is not in exile linked to the Theater")
	}
}

// Phyrexian Arena draws from the same library: which card the Theater
// exiles depends on the order, so it still asks.
func TestTheaterOfHorrorsStillAsksBesideADraw(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	pushUpkeepCard(t, g, me, "Theater of Horrors", "Enchantment")
	pushUpkeepCard(t, g, me, "Phyrexian Arena", "Enchantment")
	toMyNextUpkeep(t, g)
	ch := upkeepOrderPrompt(t, g)
	if ch == nil {
		t.Fatal("no prompt beside Phyrexian Arena, want one")
	}
	if strings.Contains(ch.TriggerOrderWhy, "can't yet compare") {
		t.Errorf("asked because a row is undescribed: %q", ch.TriggerOrderWhy)
	}
}
