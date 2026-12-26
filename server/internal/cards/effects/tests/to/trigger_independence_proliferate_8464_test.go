package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_proliferate_8464_test.go — #8464: Evolution
// Sage's "Landfall — proliferate" had no footprint, so every land drop
// beside another landfall row asked ("The game can't yet compare
// Evolution Sage's trigger with the others", trig71's seed 7172004
// T5–T7). Proliferate now declares a step that reads every counter on
// the board and on every player (CR 701.34a): beside a row that touches
// no counter, no permanent and no hidden card, it doesn't ask.

const (
	t78SageOracle      = "b45fdeab-00cc-4422-af9f-66f30a880a7c"
	t78ChocoboOracle   = "c2b082b4-5d9c-4125-b353-d1cf4f334720"
	t78NissaOracle     = "00037840-6089-42ec-8c5c-281f9f474504"
	t78AscensionOracle = "f8966fd5-2926-4ba0-b7d6-cfea40cd4e05"
)

func TestEvolutionSageDeclaresProliferate(t *testing.T) {
	rows := game.CatalogTriggers(t78SageOracle)
	if len(rows) != 1 {
		t.Fatalf("%d rows, want 1", len(rows))
	}
	if fp := rows[0].Footprint; len(fp) != 1 || fp[0].Kind != game.FootprintProliferate {
		t.Fatalf("footprint %+v, want one proliferate step", fp)
	}
}

// t78SageLandDrop is Evolution Sage and the landfall rows named under
// the active player, a 4/4 of theirs with a +1/+1 counter, three cards
// on top of the library, and a land played from hand.
func t78SageLandDrop(t *testing.T, others ...[3]string) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Evolution Sage", "Creature — Elf Druid", t78SageOracle, false)
	grown := effectstest.PushCounterCreature(g, me.ID, "Grown Bear", game.CounterPlusOne, 1)
	for _, o := range others {
		effectstest.PushCatalogPermanent(g, me.ID, o[0], o[1], o[2], false)
	}
	for i := 0; i < 3; i++ {
		effectstest.B02TopOfLibrary(me, "Library Card", "Instant")
	}
	effectstest.PlayLandFromHand(t, g, "Forest", "")
	return g, me, grown
}

// Courser's life gain touches no counter, no permanent and no card:
// every order gives the same life and the same counters.
func TestEvolutionSageBesideCourserDoesNotAsk(t *testing.T) {
	g, me, grown := t78SageLandDrop(t,
		[3]string{"Courser of Kruphix", "Enchantment Creature — Centaur", effectstest.CourserOracle},
	)
	life := me.Life
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleAnsweringProliferate(t, g)
	if me.Life != life+1 {
		t.Errorf("life %d → %d, want Courser's +1", life, me.Life)
	}
	if n := effectstest.CounterCount(g, grown, game.CounterPlusOne); n != 2 {
		t.Errorf("the bear has %d +1/+1 counters, want 2 after the proliferate", n)
	}
}

// Lotus Cobra's mana goes to a pool, which proliferate doesn't read.
func TestEvolutionSageBesideLotusCobraDoesNotAsk(t *testing.T) {
	g, _, _ := t78SageLandDrop(t,
		[3]string{"Lotus Cobra", "Creature — Snake", effectstest.B02LotusCobraOracle},
	)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
}

// Where the order shows, it still asks: a counter put on a permanent or
// a player before the proliferate gets another one, and one put after
// doesn't. A Valakut exile shows the Sage's controller a card before
// they choose (the pick rule of ADR 0018's sixty-first amendment).
func TestEvolutionSageStillAsksWhereTheOrderShows(t *testing.T) {
	for _, c := range []struct {
		name string
		row  [3]string
	}{
		{"a +1/+1 counter on its source", [3]string{"Sazh's Chocobo", "Creature — Bird", t78ChocoboOracle}},
		{"energy", [3]string{"Nissa, Worldsoul Speaker", "Creature — Elf Druid", t78NissaOracle}},
		{"a quest counter", [3]string{"Earthbender Ascension", "Enchantment", t78AscensionOracle}},
		{"an exile from the library", [3]string{"Valakut Exploration", "Enchantment", t71ValakutOracle}},
	} {
		t.Run(c.name, func(t *testing.T) {
			g, _, _ := t78SageLandDrop(t, c.row)
			ch := effectstest.SettleUntilOrderPrompt(t, g)
			if ch == nil {
				t.Fatalf("Evolution Sage beside %s did not ask", c.row[0])
			}
			if strings.Contains(ch.TriggerOrderWhy, "can't yet compare Evolution Sage") {
				t.Errorf("asked as undescribed: %q", ch.TriggerOrderWhy)
			}
		})
	}
}

// A poison counter on a player: proliferating it can end the game for
// them (CR 704.5c), so the step is refused and the batch asks.
func TestEvolutionSageAsksWhileAPlayerHasPoison(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	opp.Counters = map[string]int{game.CounterPoison: 9}
	effectstest.PushCatalogPermanent(g, me.ID, "Evolution Sage", "Creature — Elf Druid", t78SageOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Courser of Kruphix", "Enchantment Creature — Centaur", effectstest.CourserOracle, false)
	effectstest.B02TopOfLibrary(me, "Library Card", "Instant")
	effectstest.PlayLandFromHand(t, g, "Forest", "")
	ch := effectstest.SettleUntilOrderPrompt(t, g)
	if ch == nil || !strings.Contains(ch.TriggerOrderWhy, "Evolution Sage") {
		t.Fatalf("want a prompt naming Evolution Sage, got %+v", ch)
	}
}
