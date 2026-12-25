package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #8169 (data89, seed 8989302): Phyrexian Arena's your_upkeep row declares
// a draw and the 1 life a firing costs. PriceUpkeepRowLife prices it as an
// engine row, less that life (upkeep_row_life.go).

func TestIssue8169Switch(t *testing.T) {
	if !heuristic.DefaultConfig().PriceUpkeepRowLife {
		t.Error("want PriceUpkeepRowLife on in DefaultConfig")
	}
	if heuristic.BaselineConfig().PriceUpkeepRowLife {
		t.Error("want PriceUpkeepRowLife off in BaselineConfig")
	}
}

func phyrexianArena(lose int) protocol.CardView {
	c := engineCard(cardID(1), "Phyrexian Arena", "{1}{B}{B}")
	c.AbilityRows = []protocol.AbilityRowView{firingRow(protocol.PurposeView{Fires: "your_upkeep", Draws: 1, ControllerLosesLife: lose})}
	return c
}

func TestUpkeepRowIsPricedAsAnEngineLessItsLife(t *testing.T) {
	price := func(cfg heuristic.Config, lose int) float64 {
		return engineRank(t, cfg, []protocol.CardView{phyrexianArena(lose)})[0]
	}
	on, off := heuristic.DefaultConfig(), heuristic.DefaultConfig()
	off.PriceUpkeepRowLife = false
	// The card as it was: its upkeep row declared nothing.
	undeclared := engineCard(cardID(1), "Phyrexian Arena", "{1}{B}{B}")
	undeclared.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Phyrexian Arena — draw a card, lose 1 life"}}
	bare := engineRank(t, on, []protocol.CardView{undeclared})[0]
	free, paid, ruinous := price(on, 0), price(on, 1), price(on, 39)
	if !nearly(free-bare, 2*on.Weights.Hand) {
		t.Errorf("a card each upkeep adds %.3f, want two cards' %.3f", free-bare, 2*on.Weights.Hand)
	}
	if paid >= free || paid <= bare {
		t.Errorf("at 1 life a firing it is %.3f, want between %.3f and %.3f", paid, bare, free)
	}
	if !nearly(ruinous, bare) {
		t.Errorf("at 39 life a firing it is %.3f, want the bare %.3f: a yield below nothing is none", ruinous, bare)
	}
	if got := price(off, 1); !nearly(got, bare) {
		t.Errorf("with the switch off a life-costing upkeep row is %.3f, want the bare %.3f, as before it was declared", got, bare)
	}
	if got, want := price(off, 0), free; !nearly(got, want) {
		t.Errorf("with the switch off an upkeep row with no life cost is %.3f, want %.3f, as before", got, want)
	}
}

// The Arena beats a 2-mana filler at a healthy life total: seed 8989302,
// round 9 cast Cemetery Tampering (+1.50) over it.
func TestUpkeepDrawEngineBeatsAFiller(t *testing.T) {
	filler := engineCard(cardID(2), "Cemetery Tampering", "{1}{B}")
	vals := engineRank(t, heuristic.DefaultConfig(), []protocol.CardView{phyrexianArena(1), filler})
	if vals[0] <= vals[1] {
		t.Errorf("Phyrexian Arena %.3f, a bare 2-mana enchantment %.3f: want the Arena higher", vals[0], vals[1])
	}
}
