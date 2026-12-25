package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// issue8168_test.go pins #8168: Phyrexian Arena's upkeep draw is an
// engine row less the life it costs (upkeep_row_life.go).

func TestIssue8168Switch(t *testing.T) {
	if !heuristic.DefaultConfig().PriceUpkeepLifeRows {
		t.Error("want PriceUpkeepLifeRows on in DefaultConfig")
	}
	if heuristic.BaselineConfig().PriceUpkeepLifeRows {
		t.Error("want PriceUpkeepLifeRows off in BaselineConfig")
	}
}

func phyrexianArena(id string, lose int) protocol.CardView {
	c := engineCard(id, "Phyrexian Arena", "{1}{B}{B}")
	c.AbilityRows = []protocol.AbilityRowView{firingRow(protocol.PurposeView{Fires: "your_upkeep", Draws: 1, ControllerLosesLife: lose})}
	return c
}

func TestUpkeepRowIsPricedAsAnEngineLessItsLife(t *testing.T) {
	price := func(cfg heuristic.Config, lose int) float64 {
		return engineRank(t, cfg, []protocol.CardView{phyrexianArena(cardID(1), lose)})[0]
	}
	on, off := heuristic.DefaultConfig(), heuristic.DefaultConfig()
	off.PriceUpkeepLifeRows = false
	bare := price(noYield(), 1)
	free, paid, uncharged, ruinous := price(on, 0), price(on, 1), price(off, 1), price(on, 39)
	if !nearly(free-bare, 2*on.Weights.Hand) {
		t.Errorf("a card each upkeep adds %.3f over the bare %.3f, want two cards' %.3f", free-bare, bare, 2*on.Weights.Hand)
	}
	if !nearly(uncharged, bare) {
		t.Errorf("with the switch off, 1 life a firing is %.3f, want the bare %.3f, as before #8168", uncharged, bare)
	}
	if offFree := price(off, 0); !nearly(offFree, free) {
		t.Errorf("with the switch off, a free upkeep row is %.3f, want %.3f: the switch reads only rows that cost life", offFree, free)
	}
	if paid >= free || paid <= bare {
		t.Errorf("at 1 life a firing it is %.3f, want between the bare %.3f and the free %.3f", paid, bare, free)
	}
	if !nearly(ruinous, bare) {
		t.Errorf("at 39 life a firing it is %.3f, want the bare %.3f: a yield below zero counts as none", ruinous, bare)
	}
}

// 11000402 (dsc), seat 2, round 4: Phyrexian Arena was a bare +0.90 under
// Zulaport Cutthroat (+2.68) and Theater of Horrors (+1.80). Declared, it
// outprices Theater, so Arena and Cutthroat share the turn's mana.
func TestDeclaredArenaOutpricesABareEnchantment(t *testing.T) {
	theater := engineCard(cardID(2), "Theater of Horrors", "{1}{B}{R}")
	bareArena := engineCard(cardID(1), "Phyrexian Arena", "{1}{B}{B}")
	cfg := heuristic.DefaultConfig()
	before := engineRank(t, cfg, []protocol.CardView{bareArena, theater})
	if !nearly(before[0], before[1]) {
		t.Fatalf("undeclared, Arena is %.3f and Theater %.3f: want the two bare enchantments alike", before[0], before[1])
	}
	after := engineRank(t, cfg, []protocol.CardView{phyrexianArena(cardID(1), 1), theater})
	if after[0] <= after[1]+on1Card(cfg) {
		t.Errorf("declared, Arena is %.3f and Theater %.3f: want Arena more than a card above", after[0], after[1])
	}
}

func on1Card(cfg heuristic.Config) float64 { return cfg.Weights.Hand }
