package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_trig158_10063_test.go — #10063, rows trig157's
// trigger-order audit left asking where the order can't matter:
//   - Gwaihir, Greatest of the Eagles' attack row ("target attacking
//     creature gains flying") was a closure, so beside Soaring
//     Lightbringer's tapped-and-attacking Glimmer it asked "The game can't
//     yet compare Gwaihir's trigger" (2HG 157301 T6–T8). It is now the
//     described TheTargetGetsUntilEOT step.
//   - Eye of Nidhogg's "return it to its owner's hand" was a closure, and
//     once described, the card in the graveyard was read as bearing its
//     battlefield statics (FFA 157571 T9, beside Pitiless Plunderer's
//     Treasures). It is now ReturnDiedThisToHand, and a card in a graveyard
//     is read with only the abilities that function there (CR 113.6).

// t158GwaihirAttack has Gwaihir and Soaring Lightbringer under seat 0 and
// Gwaihir attack beside a fresh Bear; Gwaihir's grant targets target. It
// returns the order prompt, if any, and Gwaihir.
func t158GwaihirAttack(t *testing.T, target func(gw, bear uuid.UUID) uuid.UUID, extra ...[2]string) (*game.Game, *game.PendingChoice, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	gw := effectstest.B12Push(g, me.ID, "Gwaihir, Greatest of the Eagles", "Legendary Creature — Bird Noble", effectstest.OracleByName("Gwaihir, Greatest of the Eagles"), 5, 5)
	effectstest.B12Push(g, me.ID, "Soaring Lightbringer", "Creature — Bird Glimmer", t82LightbringerOracle, 4, 5)
	for _, e := range extra {
		effectstest.PushCatalogPermanent(g, me.ID, e[0], e[1], effectstest.OracleByName(e[0]), false)
	}
	t82Attack(t, g, me, []uuid.UUID{g.Seats[1].ID}, gw)
	var bear uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Bear" {
			bear = c.InstanceID
		}
	}
	for _, c := range g.PendingChoices {
		if c.Kind == game.PendingChoicePickTarget {
			if err := g.ResolvePickTarget(c.ID, c.Chooser, game.TargetRef{Kind: game.TargetCard, ID: target(gw, bear)}); err != nil {
				t.Fatalf("target: %v", err)
			}
			break
		}
	}
	return g, effectstest.TriggerOrderPromptFor(g, me.ID), gw
}

// Gwaihir's flying grant on himself beside the Glimmer: the Glimmer is
// made tapped and attacking after the target was chosen (CR 603.3d), and
// flying on Gwaihir touches nothing the Glimmer does. On develop it asked.
func TestGwaihirsFlyingGrantBesideTheLightbringersGlimmerDoesNotAsk(t *testing.T) {
	g, ch, gw := t158GwaihirAttack(t, func(gw, _ uuid.UUID) uuid.UUID { return gw })
	if ch != nil {
		t.Fatalf("Gwaihir's grant beside the Glimmer asked: %q", ch.TriggerOrderWhy)
	}
	for range 3 {
		effectstest.PassPriorityAroundTable(t, g)
	}
	glimmers := 0
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && c.HasSubtypeWord("Glimmer") && c.Tapped {
			glimmers++
		}
	}
	if glimmers != 1 {
		t.Errorf("%d tapped Glimmers, want 1", glimmers)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, gw, "flying") {
		t.Error("Gwaihir does not have flying")
	}
}

// t158EyeDies puts Pitiless Plunderer, a Bear wearing Eye of Nidhogg (and
// any other cards named) under seat 0 and destroys the Bear: the
// Plunderer's Treasure beside the Eye's return to hand.
func t158EyeDies(t *testing.T, extra ...[2]string) (*game.Game, *game.Player, *game.PendingChoice, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	me.TriggerOrder = game.TriggerOrderWhenItMatters
	effectstest.PushCatalogPermanent(g, me.ID, "Pitiless Plunderer", "Creature — Human Pirate", effectstest.OracleByName("Pitiless Plunderer"), false)
	for _, e := range extra {
		effectstest.PushCatalogPermanent(g, me.ID, e[0], e[1], effectstest.OracleByName(e[0]), false)
	}
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	eye := effectstest.PushCatalogPermanent(g, me.ID, "Eye of Nidhogg", "Legendary Enchantment — Aura", effectstest.OracleByName("Eye of Nidhogg"), false)
	effectstest.AttachForTest(t, g, eye, bear)
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(bear) })
	return g, me, t61Settle(t, g), eye
}

func TestEyeOfNidhoggsReturnBesideATreasureDoesNotAsk(t *testing.T) {
	g, me, ch, eye := t158EyeDies(t)
	if ch != nil {
		t.Fatalf("Eye of Nidhogg's return beside Pitiless Plunderer's Treasure asked: %q", ch.TriggerOrderWhy)
	}
	if !me.Hand.Contains(eye) {
		t.Error("Eye of Nidhogg is not in its owner's hand")
	}
	if n := treasuresOf(g, me.ID); n != 1 {
		t.Errorf("%d Treasures, want 1", n)
	}
}

// The counter-case: a graveyard-leave watcher on the board (Desecrated
// Tomb) is a reactor to the Eye leaving the graveyard, so the batch still
// asks, and the prompt names it.
func TestEyeOfNidhoggsReturnStillAsksBesideAGraveyardLeaveWatcher(t *testing.T) {
	_, _, ch, _ := t158EyeDies(t, [2]string{"Desecrated Tomb", "Enchantment"})
	if ch == nil {
		t.Fatal("the Eye's return beside Desecrated Tomb must ask")
	}
	if !strings.Contains(ch.TriggerOrderWhy, "Desecrated Tomb") {
		t.Errorf("asked for another reason: %q", ch.TriggerOrderWhy)
	}
}

// The other "return it to its owner's hand" rows declare the same step.
func TestReturnItToItsOwnersHandRowsAreDescribed(t *testing.T) {
	parallelUnlessRace(t)
	for _, name := range []string{"Eye of Nidhogg", "Endless Cockroaches", "Immortal Phoenix", "Mortus Strider", "Fallen Ideal", "Spreading Algae", "Glistening Oil"} {
		var found bool
		for _, r := range game.CatalogTriggers(effectstest.OracleByName(name)) {
			for _, s := range r.Footprint {
				if s.Kind == game.FootprintReturnSourceToHand {
					found = true
				}
			}
		}
		if !found {
			t.Errorf("%s: no row declares a return-to-hand footprint", name)
		}
	}
}
