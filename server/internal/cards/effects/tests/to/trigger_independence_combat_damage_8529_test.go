package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_combat_damage_8529_test.go — #8529: Kaust, Eyes of
// the Glade's "whenever a creature you control that was turned face up
// this turn deals combat damage to a player" row was a bare
// On(EventDealDamage, …) with no DamageWatch, so an opponent's Kaust made
// every pair of pings ask "Kaust watches damage." (12 prompts in seed
// 11510400 of data115, Purphoros beside Agate Instigator). The catalog's
// other bare combat-damage rows went through effects.OnCombatDamage in
// the same change.

const (
	kaustOracle8529           = "af78c13f-67f8-42bf-b012-482a48af4f31"
	agateInstigatorOracle8529 = "e1a2bd31-b800-47cd-8866-1b849a601b09"
	purphorosOracle8529       = "4fdbbec2-e921-4b63-958d-f9ba1e417197"
)

func TestKaustDeclaresItsCombatDamageFilter(t *testing.T) {
	found := false
	for _, r := range game.CatalogTriggers(kaustOracle8529) {
		found = found || r.DamageWatch.CombatOnly
	}
	if !found {
		t.Fatal("Kaust, Eyes of the Glade: no row declares a combat-only damage watch")
	}
}

// Two pings off one entry beside an opponent's Kaust ask nothing. On the
// base it asked "Kaust watches damage."
func TestPingersBesideKaustDoNotAsk(t *testing.T) {
	g, me := pingersBeside8177(t, kaustOracle8529)
	before := make([]int, len(g.Seats))
	for i, p := range g.Seats {
		before[i] = p.Life
	}
	effectstest.B20CastCreature(t, g, me, "Walking Corpse", "Creature — Zombie", "", 2, 2)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	for i, p := range g.Seats {
		want := before[i]
		if p.ID != me.ID {
			want -= 2
		}
		if p.Life != want {
			t.Errorf("seat %d life %d → %d, want %d", i, before[i], p.Life, want)
		}
	}
}

// The data115 board: Purphoros and Agate Instigator under the active seat,
// Kaust under the opponent, a creature cast.
func TestPurphorosAndAgateInstigatorBesideKaustDoNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Purphoros, God of the Forge", "Legendary Enchantment Creature — God", purphorosOracle8529, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Agate Instigator", "Creature — Lizard Warrior", agateInstigatorOracle8529, false)
	effectstest.PushCatalogPermanent(g, opp.ID, "Kaust, Eyes of the Glade", "Legendary Creature — Dryad Detective", kaustOracle8529, false)
	oppLife := opp.Life
	effectstest.B20CastCreature(t, g, me, "Walking Corpse", "Creature — Zombie", "", 2, 2)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	if got, want := opp.Life, oppLife-3; got != want {
		t.Errorf("opponent at %d, want %d (2 from Purphoros, 1 from Agate Instigator)", got, want)
	}
}
