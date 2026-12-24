package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// keyword_counter_pick_test.go is Config.PriceKeywordCounters (#7834).

// nightOfTheDoctorPrompt is judged58's seed 8058404: chapter II returned
// Drana, Liberator of Malakir (flying, first strike) in the bot's main
// phase, summoning sick, and asks which keyword counter goes on her.
func nightOfTheDoctorPrompt(t *testing.T) aiseat.Input {
	drana := creature(cardID(1), 0, "Drana, Liberator of Malakir", 2, 3, keywords("flying", "first strike"))
	drana.SummoningSick = true
	ch := protocol.PendingChoiceView{ID: cardID(90), Chooser: seatID(0).String(), Kind: "option_pick", Source: cardID(5)}
	var moves []legal.Move
	for i, kw := range []string{"first strike", "vigilance", "lifelink"} {
		label := "A " + kw + " counter"
		ch.PickOptions = append(ch.PickOptions, protocol.PickOptionView{Label: label, Grants: kw, GrantsTo: []string{cardID(1)}, GrantsStays: true})
		moves = append(moves, choiceMove(t, 0, ch.ID, label, map[string]any{"option_index": i}))
	}
	return input(0, newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(drana), withTurn(11, 0, "precombat_main"), withChoice(ch)), moves...)
}

func TestAKeywordCounterIsNotOneTheCreatureHas(t *testing.T) {
	in := nightOfTheDoctorPrompt(t)
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got == "A first strike counter" {
		t.Errorf("chose %q for a creature with first strike (%s)", got, d.Reason)
	}
	off := withConfig(func(c *heuristic.Config) { c.PriceKeywordCounters = false })
	if got := chose(t, in, decide(t, off, in)); got != "A first strike counter" {
		t.Errorf("with the switch off it chose %q, want the first option", got)
	}
}
