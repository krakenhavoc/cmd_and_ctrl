package heuristic_test

import (
	"fmt"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_return_value_test.go pins #8012's Config.OwnReturnPricesCreatures
// (own_return_value.go): Storm of Souls is priced by the creatures it
// returns, each a 1/1 flier.

func stormOfSouls(id string) protocol.CardView {
	return protocol.CardView{
		InstanceID: id, Name: "Storm of Souls", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Sorcery", ManaCost: "{4}{W}{W}", KnownByYou: true,
		Purpose: &protocol.PurposeView{Answers: &[]string{"value"}, ReturnsOwnGraveyard: "creatures",
			ReturnedPower: 1, ReturnedToughness: 1, ReturnedKeywords: "flying"},
	}
}

// stormBoard is data76's seed 7676400, round 9, in small: the bot's
// precombat main with six lands, Storm of Souls and a 5/5 six-drop in
// hand (Junk Winder's place), its graveyard holding n small creatures.
func stormBoard(t *testing.T, n int) aiseat.Input {
	t.Helper()
	var yard []protocol.CardView
	for i := range n {
		yard = append(yard, creature(cardID(40+i), 0, fmt.Sprintf("Dead %d", i), 2, 2))
	}
	big := creature(cardID(2), 0, "Six Drop", 5, 5)
	big.ManaCost = "{5}{U}"
	me := newSeat(0, withHand(stormOfSouls(cardID(1)), big), withGraveyard(yard...))
	opp := newSeat(1)
	v := newView([]protocol.PlayerView{me, opp, newSeat(2), newSeat(3)}, withBattlefield(manaLands(6, 0, 90)...), withTurn(9, 0, "precombat_main"))
	return input(0, v, passMove(0), castMove(t, 0, cardID(1), "Cast Storm of Souls"), castMove(t, 0, cardID(2), "Cast Six Drop"))
}

func ownReturnPricesOff() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.OwnReturnPricesCreatures = false
	return heuristic.NewWithConfig(cfg)
}

// Seven creatures in the graveyard: seven 1/1 fliers beat the six-drop.
// With the switch off Storm of Souls keeps its flat price and the
// six-drop is cast; with an empty graveyard it is not cast (#7709).
func TestStormOfSoulsIsPricedByTheCreaturesItReturns(t *testing.T) {
	in := stormBoard(t, 7)
	on, off := heuristic.New(), ownReturnPricesOff()
	t.Logf("seven: storm on %.2f, off %.2f, six-drop %.2f", rankValue(t, on, in, "Cast Storm of Souls"),
		rankValue(t, off, in, "Cast Storm of Souls"), rankValue(t, on, in, "Cast Six Drop"))
	if got := chose(t, in, decide(t, on, in)); got != "Cast Storm of Souls" {
		t.Errorf("seven creatures: chose %q, want Storm of Souls", got)
	}
	if got := chose(t, in, decide(t, off, in)); got != "Cast Six Drop" {
		t.Errorf("switch off: chose %q, want the six-drop at Storm's flat price", got)
	}
	empty := stormBoard(t, 0)
	if got := chose(t, empty, decide(t, on, empty)); got == "Cast Storm of Souls" {
		t.Errorf("empty graveyard: cast Storm of Souls, which returns nothing")
	}
	one := stormBoard(t, 1)
	if got := chose(t, one, decide(t, on, one)); got != "Cast Six Drop" {
		t.Errorf("one creature: chose %q, want the six-drop over one 1/1 flier", got)
	}
}
