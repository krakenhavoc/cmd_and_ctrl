package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// beneficial_self_pick_test.go is Config.BeneficialSelfPick (#7898,
// #3615 data71): a Beneficial player target's pick of the bot itself is
// the help it is, not a self-target.

const fertilidLandRow = "{1}{G}, Remove a +1/+1 counter from this creature: Target player searches their library for a basic land card, puts it onto the battlefield tapped, then shuffles."

func rampingFertilid(id string, players ...string) protocol.CardView {
	c := creature(id, 0, "Fertilid", 2, 2)
	c.Counters = map[string]int{"+1/+1": 2}
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: fertilidLandRow, ManaCost: "{1}{G}",
		CounterCostN: 1, CounterCostKind: "+1/+1", CounterCostSelf: true,
		TargetMode:   "player",
		LegalTargets: &protocol.LegalTargetsView{Players: players, Min: 1, Max: 1, Beneficial: true},
		Purpose:      &protocol.PurposeView{Lands: 1},
	}}
	return c
}

func fertilidAt(t *testing.T, src, player, name string) legal.Move {
	return activateMove(t, 0, src, "Fertilid: "+fertilidLandRow+" targeting "+name, nil,
		map[string]string{"kind": "player", "id": player})
}

// data71's seed 7102005 (seq 1818) cut down to an earlier board: the bot
// with a Fertilid holding both counters, two lands and nothing else to
// cast. Its own land is the pick; off, its pick of itself pays
// SelfTargetPenalty, below the opponent's, and it passes. (On the full
// round-10 board, nine lands out, the own pick rises from -2.75 to -0.05,
// above the opponents' -1.65 and just below a pass: a tenth land and a
// smaller Fertilid are worth about nothing there.)
func TestFertilidFetchesTheBotsOwnLand(t *testing.T) {
	me, opp := newSeat(0, withLife(37)), newSeat(1, withLife(32))
	f := rampingFertilid(cardID(1), me.ID, opp.ID)
	cards := append([]protocol.CardView{f}, manaLands(2, 0, 100)...)
	in := input(0, newView([]protocol.PlayerView{me, opp},
		withBattlefield(cards...), withTurn(10, 0, "postcombat_main")),
		passMove(0),
		fertilidAt(t, f.InstanceID, opp.ID, opp.Name),
		fertilidAt(t, f.InstanceID, me.ID, me.Name),
	)
	want := "Fertilid: " + fertilidLandRow + " targeting " + me.Name
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != want {
		t.Errorf("the heuristic chose %q, want %q", got, want)
	}
	off := withConfig(func(c *heuristic.Config) { c.BeneficialSelfPick = false })
	if got := chose(t, in, decide(t, off, in)); got == want {
		t.Errorf("with BeneficialSelfPick off the heuristic still fetched its own land; the test shows nothing")
	}
}
