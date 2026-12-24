package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// legend_keep_test.go is #7594's Config.PriceLegendKeep.

func legendView(bf ...protocol.CardView) protocol.GameView {
	ids := make([]string, 0, len(bf))
	for _, c := range bf {
		if c.Controller == seatID(0).String() {
			ids = append(ids, c.InstanceID)
		}
	}
	return newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(bf...),
		withTurn(9, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "legend", Kind: "legend_rule", Chooser: seatID(0).String(),
			Reason:     "Legend rule — keep one " + bf[0].Name,
			Source:     bf[0].InstanceID,
			PickTarget: &protocol.LegalTargetsView{Cards: ids, Min: 1, Max: 1},
		}))
}

func noLegendKeep(c *heuristic.Config) { c.PriceLegendKeep = false }

func legendPolicy(edit func(*heuristic.Config)) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	edit(&c)
	return heuristic.NewWithConfig(c)
}

// data55, 7701005 T9: a token copy of Azlask is listed first. Both are
// 2/2 and summoning sick; the card stays, the token goes. Off, the first
// listed, the token, stays.
func TestLegendRuleKeepsTheCardOverItsToken(t *testing.T) {
	legend := func(c *protocol.CardView) {
		c.TypeLine = "Legendary Creature — Eldrazi"
		c.SummoningSick = true
	}
	token := creature(cardID(1), 0, "Azlask, the Swelling Scourge", 2, 2, legend, func(c *protocol.CardView) { c.IsToken = true })
	card := creature(cardID(2), 0, "Azlask, the Swelling Scourge", 2, 2, legend)
	in := input(0, legendView(token, card),
		choiceMove(t, 0, "legend", "the token", map[string]any{"target": cardTarget(token.InstanceID)}),
		choiceMove(t, 0, "legend", "the card", map[string]any{"target": cardTarget(card.InstanceID)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "the card" {
		t.Errorf("the heuristic kept %q, want the card", got)
	}
	if got := chose(t, in, decide(t, legendPolicy(noLegendKeep), in)); got != "the token" {
		t.Errorf("with PriceLegendKeep off the heuristic kept %q; the test no longer shows the difference", got)
	}
}

// data55, 7700906 T4: two Omos with two everything counters each, the
// first listed tapped. The untapped one stays.
func TestLegendRuleKeepsTheUntappedCopy(t *testing.T) {
	omo := func(c *protocol.CardView) {
		c.TypeLine = "Legendary Creature — Shapeshifter Noble"
		c.Counters = map[string]int{"everything": 2}
	}
	tapped := creature(cardID(1), 0, "Omo, Queen of Vesuva", 1, 5, omo, func(c *protocol.CardView) { c.Tapped = true })
	ready := creature(cardID(2), 0, "Omo, Queen of Vesuva", 1, 5, omo)
	in := input(0, legendView(tapped, ready),
		choiceMove(t, 0, "legend", "the tapped Omo", map[string]any{"target": cardTarget(tapped.InstanceID)}),
		choiceMove(t, 0, "legend", "the untapped Omo", map[string]any{"target": cardTarget(ready.InstanceID)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "the untapped Omo" {
		t.Errorf("the heuristic kept %q, want the untapped one", got)
	}
}

// 7701007 T11: Arvinox 9/9 over its 1/1 token copy, whichever is listed
// first.
func TestLegendRuleKeepsTheBiggerCopy(t *testing.T) {
	legend := func(c *protocol.CardView) { c.TypeLine = "Legendary Artifact Creature — Horror" }
	token := creature(cardID(1), 0, "Arvinox, the Mind Flail", 1, 1, legend, func(c *protocol.CardView) { c.IsToken = true })
	big := creature(cardID(2), 0, "Arvinox, the Mind Flail", 9, 9, legend)
	in := input(0, legendView(token, big),
		choiceMove(t, 0, "legend", "the 1/1 token", map[string]any{"target": cardTarget(token.InstanceID)}),
		choiceMove(t, 0, "legend", "the 9/9", map[string]any{"target": cardTarget(big.InstanceID)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "the 9/9" {
		t.Errorf("the heuristic kept %q, want the 9/9", got)
	}
}

func TestPriceLegendKeepIsOnByDefault(t *testing.T) {
	if !heuristic.DefaultConfig().PriceLegendKeep || heuristic.BaselineConfig().PriceLegendKeep {
		t.Error("PriceLegendKeep: want on in DefaultConfig and off in BaselineConfig")
	}
}
