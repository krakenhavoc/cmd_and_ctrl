package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_drains_test.go pins #6791's drain slice
// (Config.BlockLifeGainDrains): Marauding Blight-Priest's "each opponent
// loses 1 life" fires once per lifelink attacker's damage, blocked or not.

func blightPriest(id string, controller int) protocol.CardView {
	c := creature(id, controller, "Marauding Blight-Priest", 3, 2)
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Marauding Blight-Priest — each opponent loses 1 life",
		Purpose: &protocol.PurposeView{Fires: "life_gain", LoseLifeEachOpponent: 1}}}
	return c
}

func lifelinker(id string, controller int, name string, power, tough int) protocol.CardView {
	c := asToken(creature(id, controller, name, power, tough))
	c.Abilities = []string{"Lifelink"}
	return c
}

// At 16 life, three 2/2 lifelink tokens leave 10 by their damage alone,
// above BlockChumpLife, so a Grizzly Bears card does not trade for a
// token. With the Blight-Priest at home the three life-gain events take
// 3 more: 7 left, a desperate combat, and the Bears block.
func TestABlockCountsTheAttackersLifelinkDrains(t *testing.T) {
	b := blockTable{
		life: 16,
		attackers: []protocol.CardView{
			lifelinker(cardID(900), 1, "Vampire", 2, 2),
			lifelinker(cardID(901), 1, "Vampire", 2, 2),
			lifelinker(cardID(902), 1, "Vampire", 2, 2),
		},
		blockers: []protocol.CardView{creature(cardID(1), 0, "Grizzly Bears", 2, 2)},
		others:   []protocol.CardView{blightPriest(cardID(950), 1)},
	}
	if got := b.decide(t, nil); got != "Block Vampire with Grizzly Bears" {
		t.Fatalf("chose %q; want the Bears to block", got)
	}
	if got := b.decide(t, func(c *heuristic.Config) { c.BlockLifeGainDrains = false }); got != "No blocks" {
		t.Fatalf("with BlockLifeGainDrains off chose %q; want the old No blocks", got)
	}
	// No drain row: the same combat is not desperate.
	b.others = nil
	if got := b.decide(t, nil); got != "No blocks" {
		t.Fatalf("without the Blight-Priest chose %q; want No blocks", got)
	}
}
