package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sacrifice_pick_test.go is Config.SacrificePickPayoffs
// (sacrifice_pick.go, #7241), from #3615's judged24 window
// judged-03cd5e05-1125-s3 (seed 242000, table 20, round 6,
// mono-black-aristocrats, seat 3).

func vindictiveVampire(id string) protocol.CardView {
	c := creature(id, 0, "Vindictive Vampire", 2, 3, withCost("{3}{B}{B}"))
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered",
		Label: "Vindictive Vampire — 1 damage to each opponent, gain 1 life",
		Purpose: &protocol.PurposeView{DeathPayoff: true, DeathPayoffOthersOnly: true,
			DamageEachOpponent: 1, LifeGain: 1}}}
	return c
}

// fleshbag is Fleshbag Marauder after its enters trigger: a 3/1 Zombie
// whose one row is spent.
func fleshbag(id string) protocol.CardView {
	c := creature(id, 0, "Fleshbag Marauder", 3, 1, withCost("{2}{B}"))
	c.TypeLine = "Creature — Zombie Warrior"
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered",
		Label: "When Fleshbag Marauder enters, each player sacrifices a creature."}}
	return c
}

func syrKonrad(id string) protocol.CardView {
	c := creature(id, 0, "Syr Konrad, the Grim", 5, 4, withCost("{3}{B}{B}"))
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered",
		Label: "Syr Konrad, the Grim — 1 damage to each opponent",
		Purpose: &protocol.PurposeView{DeathPayoff: true, DeathPayoffAnyCreature: true,
			DamageEachOpponent: 1}}}
	return c
}

// The bot's own Fleshbag Marauder resolved: the bot sacrificed
// Vindictive Vampire, a payoff, and kept the spent 3/1 whose death fires
// the Vampire and Syr Konrad.
func TestAnEdictGivesUpTheSpentCreatureNotThePayoff(t *testing.T) {
	in := edict(t,
		creature(cardID(1), 0, "Wurmcoil Engine", 6, 6, withCost("{6}")),
		vindictiveVampire(cardID(2)),
		syrKonrad(cardID(3)),
		fleshbag(cardID(4)),
	)
	off := heuristic.DefaultConfig()
	off.SacrificePickPayoffs = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "sacrifice Vindictive Vampire" {
		t.Fatalf("SacrificePickPayoffs off chose %q, want the old answer (the Vampire): the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "sacrifice Fleshbag Marauder" {
		t.Errorf("chose %q, want the spent Fleshbag Marauder, which fires both payoffs", got)
	}
}

// With no payoff on the board, the pick is still the smallest loss.
func TestAnEdictWithoutPayoffsStillGivesUpTheLeast(t *testing.T) {
	in := edict(t,
		creature(cardID(1), 0, "Wurmcoil Engine", 6, 6, withCost("{6}")),
		fleshbag(cardID(4)),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "sacrifice Fleshbag Marauder" {
		t.Errorf("chose %q, want the smaller creature", got)
	}
}
