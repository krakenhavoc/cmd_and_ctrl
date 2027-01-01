package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_padeem_thopter_10049_test.go — #10049 (trig154's
// audit, 154204 T9): Thopter Spy Network's upkeep Thopter beside Padeem,
// Consul of Innovation's upkeep draw asked, for Padeem's "if you control
// the artifact with the greatest mana value or tied for it", which was a
// read of the whole battlefield. It is now FootprintCondGreatestArtifact,
// a read of the artifacts alone: a mana value 0 Thopter can't top a {3}
// artifact, so the order can't show.

// t206PadeemTable is my upkeep with Padeem, Thopter Spy Network and my
// {3} artifact; theirs adds an opponent's artifact of that mana value.
func t206PadeemTable(t *testing.T, theirs string) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Padeem, Consul of Innovation", "Legendary Creature — Vedalken Artificer", effectstest.OracleByName("Padeem, Consul of Innovation"), false)
	effectstest.PushCatalogPermanent(g, me.ID, "Thopter Spy Network", "Enchantment", effectstest.OracleByName("Thopter Spy Network"), false)
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Plain Idol",
		TypeLine: "Artifact", ManaCost: "{3}", Owner: me.ID, Controller: me.ID})
	if theirs != "" {
		opp := g.Seats[1]
		effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Their Idol",
			TypeLine: "Artifact", ManaCost: theirs, Owner: opp.ID, Controller: opp.ID})
	}
	return g, me
}

// The audit's batch: the Thopter can't take the greatest mana value from my
// {3} artifact, and Padeem's draw changes no permanent. No order prompt; I
// draw and make a Thopter.
func TestThopterSpyNetworkBesidePadeemDoesNotAsk10049(t *testing.T) {
	g, me := t206PadeemTable(t, "")
	hand := me.Hand.Size()
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	if ch := effectstest.TriggerOrderPrompt(g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if got := me.Hand.Size(); got != hand+1 {
		t.Errorf("hand %d → %d, want Padeem's draw", hand, got)
	}
	if got := effectstest.CountOnBattlefield(g, "Thopter", me.ID); got != 1 {
		t.Errorf("%d Thopters, want 1", got)
	}
}

// Beside a tie an opponent holds, the Thopter still can't change who ties:
// I tie already. Still no prompt.
func TestThopterSpyNetworkBesidePadeemWithATieDoesNotAsk10049(t *testing.T) {
	g, _ := t206PadeemTable(t, "{3}")
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	if ch := effectstest.TriggerOrderPrompt(g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
}
