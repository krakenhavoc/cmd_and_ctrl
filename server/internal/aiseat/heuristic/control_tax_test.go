package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// control_tax_test.go is Config.PriceControlTax (#7496): Custody Battle's
// "target opponent gains control of this creature unless you sacrifice a
// land", asked in the bot's own upkeep.

const (
	payTheLand   = "Sacrifice a land"
	handItOver   = "Target opponent gains control"
	controlTaxID = "choice-custody-battle"
)

func controlTaxOff() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceControlTax = false
	return heuristic.NewWithConfig(cfg)
}

func brushland(id string) protocol.CardView {
	c := land(id, 0)
	c.Name, c.TypeLine = "Brushland", "Land"
	c.ManaAbilities = []protocol.ManaAbilityView{
		{Index: 0, TapCost: true, Produced: "{C}"},
		{Index: 1, TapCost: true, Produced: "{G|W}"},
	}
	return c
}

func custodyPlains(id string) protocol.CardView {
	c := land(id, 0)
	c.Name, c.TypeLine = "Plains", "Basic Land — Plains"
	c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{W}"}}
	return c
}

// custodyInput is the option pick in seat 0's upkeep with `taxed` the
// creature Custody Battle enchants.
func custodyInput(t *testing.T, turn int, hand []protocol.CardView, taxed protocol.CardView, rest ...protocol.CardView) aiseat.Input {
	t.Helper()
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1), newSeat(2), newSeat(3)},
		withTurn(turn, 0, "upkeep"),
		withBattlefield(append([]protocol.CardView{taxed}, rest...)...),
		withChoice(protocol.PendingChoiceView{
			ID: controlTaxID, Kind: "option_pick", Chooser: seatID(0).String(), Source: taxed.InstanceID,
			Reason: "Custody Battle — sacrifice a land, or the target opponent gains control of this creature",
			PickOptions: []protocol.PickOptionView{
				{Label: payTheLand, Sacrifices: "land"},
				{Label: handItOver, GivesSourceTo: seatID(1).String()},
			},
		}))
	return input(0, v,
		choiceMove(t, 0, controlTaxID, payTheLand, map[string]any{"option_index": 0}),
		choiceMove(t, 0, controlTaxID, handItOver, map[string]any{"option_index": 1}))
}

func custodyHand() []protocol.CardView {
	innkeeper := creature(cardID(20), 0, "Prosperous Innkeeper", 1, 1)
	innkeeper.ManaCost = "{1}{G}"
	cavalier := creature(cardID(21), 0, "Gustcloak Cavalier", 2, 2, keywords("flanking"))
	cavalier.ManaCost = "{3}{W}{W}"
	return []protocol.CardView{innkeeper, cavalier}
}

func knightOfGlory() protocol.CardView {
	k := creature(cardID(1), 0, "Knight of Glory", 2, 1, keywords("exalted"), protection(proColor("B", "black")))
	k.ManaCost = "{1}{W}"
	return k
}

// The issue's board, seed 7560102 A turn 3: three lands, Prosperous
// Innkeeper and Gustcloak Cavalier in hand. The Knight goes, the land stays.
func TestCustodyBattleTakesTheKnightNotALandItNeeds(t *testing.T) {
	in := custodyInput(t, 3, custodyHand(), knightOfGlory(), planForest(cardID(2)), brushland(cardID(3)), custodyPlains(cardID(4)))
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != handItOver {
		t.Errorf("chose %q (%s), want to hand the Knight over", got, d.Reason)
	}
	if got := chose(t, in, decide(t, controlTaxOff(), in)); got != payTheLand {
		t.Errorf("PriceControlTax off chose %q; this board no longer shows the problem", got)
	}
}

// The same three lands keep a creature worth more than they are.
func TestCustodyBattleIsPaidForACreatureWorthMoreThanTheLand(t *testing.T) {
	dragon := creature(cardID(1), 0, "Shivan Dragon", 5, 5, keywords("flying"))
	dragon.ManaCost = "{4}{R}{R}"
	in := custodyInput(t, 3, custodyHand(), dragon, planForest(cardID(2)), brushland(cardID(3)), custodyPlains(cardID(4)))
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != payTheLand {
		t.Errorf("chose %q (%s), want a land for a 5/5 flier", got, d.Reason)
	}
}

// With the mana the deck wants out and nothing to cast, a spare land is
// cheaper than the Knight.
func TestCustodyBattleIsPaidWithASpareLand(t *testing.T) {
	var lands []protocol.CardView
	for i := range 9 {
		lands = append(lands, planForest(cardID(30+i)))
	}
	in := custodyInput(t, 12, nil, knightOfGlory(), lands...)
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != payTheLand {
		t.Errorf("chose %q (%s), want one of nine lands", got, d.Reason)
	}
}

// A prompt from a restore point made before the options said what they
// give up keeps the first answer.
func TestAnUndeclaredControlTaxKeepsTheFirstAnswer(t *testing.T) {
	in := custodyInput(t, 3, custodyHand(), knightOfGlory(), planForest(cardID(2)), brushland(cardID(3)), custodyPlains(cardID(4)))
	opts := in.View.PendingChoices[0].PickOptions
	opts[0].Sacrifices, opts[1].GivesSourceTo = "", ""
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != payTheLand {
		t.Errorf("chose %q, want the first answer", got)
	}
}

func TestPriceControlTaxIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().PriceControlTax || heuristic.BaselineConfig().PriceControlTax {
		t.Error("want PriceControlTax on in DefaultConfig and off in BaselineConfig")
	}
}
