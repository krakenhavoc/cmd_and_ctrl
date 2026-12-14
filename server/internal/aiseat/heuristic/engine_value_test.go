package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #6595: a planeswalker's cast is priced with its printed loyalty, and a
// sacrifice-outlet Altar as an outlet, not a mana source.

func elspeth(id string) protocol.CardView {
	c := spell(id, 0, "Elspeth, Sun's Champion", "{4}{W}{W}")
	c.TypeLine = "Legendary Planeswalker — Elspeth"
	c.StartingLoyalty = 4
	return c
}

func TestPlaneswalkerCastIsPricedWithItsLoyalty(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	e := elspeth(cardID(1))
	with, _ := castRank(t, cfg, e)
	off := cfg
	off.PricePlaneswalkerLoyalty = false
	without, _ := castRank(t, off, e)
	if d, want := with-without, 4*cfg.Weights.Loyalty; d < want-1e-9 || d > want+1e-9 {
		t.Errorf("four loyalty add %.2f to the cast, want %.2f", d, want)
	}
	bear := creature(cardID(2), 0, "Grizzly Bears", 2, 2)
	bear.ManaCost = "{1}{G}"
	if b, _ := castRank(t, cfg, bear); with <= b {
		t.Errorf("Elspeth %.2f is not above a 2/2 %.2f", with, b)
	}
	if heuristic.BaselineConfig().PricePlaneswalkerLoyalty || !heuristic.DefaultConfig().PricePlaneswalkerLoyalty {
		t.Error("want PricePlaneswalkerLoyalty on in DefaultConfig and off in BaselineConfig")
	}
}

func ashnodsAltar(id string) protocol.CardView {
	c := spell(id, 0, "Ashnod's Altar", "{3}")
	c.TypeLine = "Artifact"
	c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, Ref: "own:0", Produced: "{C}{C}",
		Label: "Sacrifice a creature: Add {C}{C}", SacrificesOther: true}}
	return c
}

func deathPayoffCreature(id string) protocol.CardView {
	c := creature(id, 0, "Blood Artist", 0, 1)
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Whenever Blood Artist or another creature dies, target player loses 1 life and you gain 1 life.",
		Purpose: &protocol.PurposeView{DeathPayoff: true}}}
	return c
}

func spirit(id string) protocol.CardView {
	c := creature(id, 0, "Spirit", 1, 1)
	c.IsToken = true
	return c
}

func TestSacOutletAltarIsPricedByItsPayoffsAndFodder(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	a := ashnodsAltar(cardID(1))
	bare, _ := castRank(t, cfg, a)
	off := cfg
	off.PriceSacOutlets = false
	asRock, _ := castRank(t, off, a)
	if bare <= asRock {
		t.Errorf("an Altar with nothing to sacrifice: %.2f as an outlet, %.2f as a rock — want the utility price above the rock", bare, asRock)
	}
	// Payoffs without fodder, and fodder without payoffs, add nothing.
	if v, _ := castRank(t, cfg, a, deathPayoffCreature(cardID(2))); v != bare {
		t.Errorf("a payoff and no tokens move the Altar %.2f -> %.2f", bare, v)
	}
	if v, _ := castRank(t, cfg, a, spirit(cardID(3)), spirit(cardID(4))); v != bare {
		t.Errorf("tokens and no payoff move the Altar %.2f -> %.2f", bare, v)
	}
	full, _ := castRank(t, cfg, a, deathPayoffCreature(cardID(2)), spirit(cardID(3)), spirit(cardID(4)))
	if d, want := full-bare, 2*cfg.DeathPayoff; d < want-1e-9 || d > want+1e-9 {
		t.Errorf("one payoff and two Spirits add %.2f, want %.2f", d, want)
	}
	// An opponent's tokens are no fodder.
	theirs := spirit(cardID(5))
	theirs.Controller = seatID(1).String()
	if v, _ := castRank(t, cfg, a, deathPayoffCreature(cardID(2)), theirs); v != bare {
		t.Errorf("an opponent's token moves the Altar %.2f -> %.2f", bare, v)
	}
	if heuristic.BaselineConfig().PriceSacOutlets || !heuristic.DefaultConfig().PriceSacOutlets {
		t.Error("want PriceSacOutlets on in DefaultConfig and off in BaselineConfig")
	}
}

// A rock that taps for mana is still a mana source.
func TestTapRockIsNotAnOutlet(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	r := spell(cardID(1), 0, "Mind Stone", "{2}")
	r.TypeLine = "Artifact"
	r.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, Ref: "own:0", Produced: "{C}", TapCost: true}}
	off := cfg
	off.PriceSacOutlets = false
	on, _ := castRank(t, cfg, r)
	was, _ := castRank(t, off, r)
	if on != was {
		t.Errorf("Mind Stone %.2f with outlets priced, %.2f without — want the same", on, was)
	}
}
