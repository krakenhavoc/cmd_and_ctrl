package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_cast_8833c_test.go — #8833: cast triggers that act
// on their own source or controller (untap, counters, a pump, a loot).

var types8833c = map[string]string{
	"Myth Realized": "Enchantment", "Customs Depot": "Enchantment", "Paradox Engine": "Legendary Artifact",
	"Mine Is the Only Truth": "Ongoing Scheme", "Stalking Tiger Avatar": "Vanguard", "Deeproot Waters": "Enchantment",
}

func TestThe8833CRowsDoNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	noAsk8833(t, "Sorcery", types8833c,
		"Burning Prophet", "Elusive Spellfist", "TVA Bureaucrat", "Gale, Temporal Conduit",
		"Gelectrode", "Leonin Battlemage", "Merrow Levitator", "Harnesser of Storms", "Mine Is the Only Truth",
		"Sturdy Hatchling", "Shrewd Hatchling", "Magmaroth", "Myth Realized", "Paradox Engine")
	noAsk8833(t, "Creature — Bear", types8833c,
		"Noxious Hatchling", "Sturdy Hatchling", "Defiler of Vigor", "Mine Is the Only Truth", "Paradox Engine")
	// A "you may" beside a draw waits for what the draw shows, and a
	// payment beside a new permanent for what can pay, so these sit beside
	// a token or a counter instead.
	for _, p := range [][2]string{
		{"Nettle Sentinel", "Deeproot Waters"}, {"Primordial Sage", "Deeproot Waters"},
		{"Customs Depot", "Defiler of Vigor"}, {"Stalking Tiger Avatar", "Defiler of Vigor"},
	} {
		t.Run(p[0]+" beside "+p[1], func(t *testing.T) {
			g, me := board8833(t, types8833c, p[0], p[1])
			if asked := cast8833(t, g, me, "Creature — Merfolk Wizard"); asked != nil {
				t.Errorf("asked: %q", asked.TriggerOrderWhy)
			}
		})
	}
}

// named8833 is the one permanent of that name.
func named8833(t *testing.T, g *game.Game, name string) *game.Card {
	t.Helper()
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].Name == name {
			return &g.Battlefield.Cards[i]
		}
	}
	t.Fatalf("no %s on the battlefield", name)
	return nil
}

// live8833 is that permanent as the layers show it.
func live8833(t *testing.T, g *game.Game, name string) game.Card {
	t.Helper()
	c, ok := g.LookupCardForEffect(named8833(t, g, name).InstanceID)
	if !ok {
		t.Fatalf("no %s", name)
	}
	return c
}

func TestThe8833CRowsStillDoWhatTheyDid(t *testing.T) {
	parallelUnlessRace(t)
	t.Run("pump", func(t *testing.T) {
		g, me := board8833(t, types8833c, "Burning Prophet", "Elusive Spellfist")
		before := [2]int{live8833(t, g, "Burning Prophet").Effective().Power, live8833(t, g, "Elusive Spellfist").Effective().Power}
		cast8833(t, g, me, "Sorcery")
		for i, n := range []string{"Burning Prophet", "Elusive Spellfist"} {
			if got := live8833(t, g, n).Effective().Power; got != before[i]+1 {
				t.Errorf("%s has power %d, want %d", n, got, before[i]+1)
			}
		}
		effectstest.AssertRestrictions(t, g, named8833(t, g, "Elusive Spellfist").InstanceID, game.CantBeBlocked)
	})
	t.Run("loot", func(t *testing.T) {
		g, me := board8833(t, types8833c, "Gale, Temporal Conduit")
		hand, yard := me.Hand.Size(), me.Graveyard.Size()
		cast8833(t, g, me, "Sorcery")
		// Divination draws two; the loot draws one and discards one.
		if h, y := me.Hand.Size()-hand, me.Graveyard.Size()-yard; h != 2 || y != 2 {
			t.Errorf("%d more cards in hand and %d in the graveyard, want 2 and 2", h, y)
		}
	})
	t.Run("untap this", func(t *testing.T) {
		names := []string{"Gelectrode", "Leonin Battlemage", "Pristine Angel", "Merrow Levitator"}
		g, me := board8833(t, types8833c, append(names, "Nettle Sentinel")...)
		for _, n := range append(names, "Nettle Sentinel") {
			named8833(t, g, n).Tapped = true
		}
		cast8833(t, g, me, "Sorcery")
		for _, n := range names {
			if named8833(t, g, n).Tapped {
				t.Errorf("%s is still tapped", n)
			}
		}
		if !named8833(t, g, "Nettle Sentinel").Tapped {
			t.Error("a blue spell untapped Nettle Sentinel")
		}
	})
	t.Run("untap all nonland", func(t *testing.T) {
		g, me := board8833(t, types8833c, "Paradox Engine")
		effectstest.B21Push(g, me.ID, "Forest", "Basic Land — Forest", "", 0, 0)
		for _, n := range []string{"Paradox Engine", "Bear One", "Forest", "Foe One"} {
			named8833(t, g, n).Tapped = true
		}
		cast8833(t, g, me, "Sorcery")
		for n, want := range map[string]bool{"Paradox Engine": false, "Bear One": false, "Forest": true, "Foe One": true} {
			if got := named8833(t, g, n).Tapped; got != want {
				t.Errorf("%s tapped %v, want %v", n, got, want)
			}
		}
	})
	t.Run("counters", func(t *testing.T) {
		g, me := board8833(t, types8833c, "Magmaroth", "Shrewd Hatchling", "Noxious Hatchling", "Myth Realized")
		for _, n := range []string{"Magmaroth", "Shrewd Hatchling", "Noxious Hatchling"} {
			c := named8833(t, g, n)
			c.Toughness, c.Counters = 6, map[string]int{game.CounterMinusOne: 1}
		}
		cast8833(t, g, me, "Sorcery")
		for _, w := range []struct {
			name, kind string
			n          int
		}{
			{"Magmaroth", game.CounterMinusOne, 0},
			{"Shrewd Hatchling", game.CounterMinusOne, 0},
			{"Noxious Hatchling", game.CounterMinusOne, 1},
			{"Myth Realized", game.CounterLore, 1},
		} {
			if got := named8833(t, g, w.name).Counters[w.kind]; got != w.n {
				t.Errorf("%s has %d %s counters, want %d", w.name, got, w.kind, w.n)
			}
		}
	})
	t.Run("you may draw", func(t *testing.T) {
		g, me := board8833(t, types8833c, "Primordial Sage", "Mine Is the Only Truth")
		hand := me.Hand.Size()
		cast8833(t, g, me, "Creature — Bear")
		if got := me.Hand.Size() - hand; got != 2 {
			t.Errorf("drew %d, want 2", got)
		}
	})
	t.Run("counter on each creature", func(t *testing.T) {
		g, me := board8833(t, types8833c, "Defiler of Vigor")
		cast8833(t, g, me, "Creature — Bear")
		for n, want := range map[string]int{"Defiler of Vigor": 1, "Bear One": 1, "Bear Two": 1, "Foe One": 0, "Grizzly Bears": 0} {
			if got := named8833(t, g, n).Counters[game.CounterPlusOne]; got != want {
				t.Errorf("%s has %d +1/+1 counters, want %d", n, got, want)
			}
		}
	})
}

// The Angel's own static reads whether it is untapped, so its row always
// asks. A loot discards from what another trigger draws, an untap undoes or is
// undone by a tap, a new token takes a counter only if it is there first,
// and a "you may" can wait for what a draw shows.
func TestThe8833CRowsStillAskWhereTheOrderMatters(t *testing.T) {
	parallelUnlessRace(t)
	asks8833(t, "Sorcery", types8833c, "Pristine Angel", "Young Pyromancer")
	asks8833(t, "Sorcery", types8833c, "Gale, Temporal Conduit", "Archmage Emeritus")
	asks8833(t, "Sorcery", types8833c, "Burning Prophet", "Archmage Emeritus")
	asks8833(t, "Creature — Merfolk Wizard", types8833c, "Defiler of Vigor", "Deeproot Waters")
	asks8833(t, "Creature — Merfolk Wizard", types8833c, "Paradox Engine", "Merrow Reejerey")
	asks8833(t, "Creature — Bear", types8833c, "Primordial Sage", "Beast Whisperer")
	asks8833(t, "Creature — Bear", types8833c, "Customs Depot", "Beast Whisperer")
}
