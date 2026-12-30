package teststo

import (
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_closures_trig196b_8724_test.go — three more rows of
// #8724 that were closures over a step that already declares a footprint,
// so each asked "The game can't yet compare X's trigger with the others"
// beside every partner: Midnight Guard's "untap this creature"
// (UntapThis), Ior Ruin Expedition's "you may put a quest counter on this
// enchantment" (CounterOnThis) and Rabaroo Troop's "gains flying until
// end of turn and you gain 1 life" (ThisKeywordsUntilEOT, then GainLife).

// A Bear entering beside a tapped Midnight Guard and Soul Warden: the
// untap and the gain touch nothing the other reads.
func TestTrig196MidnightGuardBesideSoulWardenDoesNotAsk(t *testing.T) {
	g, me := board8833(t, nil, "Midnight Guard", "Soul Warden")
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].Name == "Midnight Guard" {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
	life := me.Life
	if asked := cast8833(t, g, me, "Creature — Bear"); asked != nil {
		t.Fatalf("asked: %q", asked.TriggerOrderWhy)
	}
	if me.Life != life+1 {
		t.Errorf("life %d → %d, want Soul Warden's +1", life, me.Life)
	}
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Midnight Guard" && c.Tapped {
			t.Error("Midnight Guard is still tapped")
		}
	}
}

// t196bLandfall puts the named catalog permanents onto my battlefield,
// has a land of that type enter by effect, settles the stack and returns
// the first order prompt.
func t196bLandfall(t *testing.T, land, landType string, cards ...[3]string) (*game.Game, *game.Player, *game.PendingChoice, int) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	for _, c := range cards {
		effectstest.PushCatalogPermanent(g, me.ID, c[0], c[1], effectstest.OracleByName(c[0]), false)
	}
	effectstest.ToMain(t, g)
	life := me.Life
	effectstest.B34LandEntersByEffect(t, g, me, land, landType)
	return g, me, t61Settle(t, g), life
}

// Ior Ruin Expedition's "you may put a quest counter" beside Courser of
// Kruphix's gain: no order prompt. Whether the counter goes on is its
// own "you may" (s82_old_b088_cards_test.go covers both answers).
func TestTrig196IorRuinExpeditionBesideCourserDoesNotAsk(t *testing.T) {
	_, _, asked, _ := t196bLandfall(t, "Island", "Basic Land — Island", [3]string{"Ior Ruin Expedition", "Enchantment"}, t83Courser)
	if asked != nil {
		t.Fatalf("asked: %q", asked.TriggerOrderWhy)
	}
}

// Rabaroo Troop's flying and life beside Courser of Kruphix's gain: no
// prompt, two life, and the Troop flies.
func TestTrig196RabarooTroopBesideCourserDoesNotAsk(t *testing.T) {
	g, me, asked, life := t196bLandfall(t, "Plains", "Basic Land — Plains", [3]string{"Rabaroo Troop", "Creature — Kangaroo"}, t83Courser)
	if asked != nil {
		t.Fatalf("asked: %q", asked.TriggerOrderWhy)
	}
	if me.Life != life+2 {
		t.Errorf("life %d → %d, want +1 from the Troop and +1 from Courser", life, me.Life)
	}
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Rabaroo Troop" && !slices.Contains(c.Effective().Abilities, "flying") {
			t.Errorf("the Troop doesn't fly: %v", c.Effective().Abilities)
		}
	}
}
