package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// biter_counters_test.go is #8308 (Config.PriceBiterCounters): Archdruid's
// Charm's counter-then-bite is priced at the biter's grown power.

const (
	charmAtBeast     = "Cast Archdruid's Charm: Trostani bites the Beast"
	charmAtGrumgully = "Cast Archdruid's Charm: Trostani bites Grumgully"
)

// archdruidsCharm is the catalog's charm: its second bullet declares the
// biter and its one counter.
func archdruidsCharm() protocol.CardView {
	c := spell(cardID(90), 0, "Archdruid's Charm", "{G}{G}{G}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"pump", "remove"}}
	c.Modes = &protocol.ModeSpecView{Min: 1, Max: 1, Options: []protocol.ModeOptionView{
		{Label: "Search your library for a creature or land card and reveal it."},
		{Label: "Put a +1/+1 counter on target creature you control. It deals damage equal to its power to target creature you don't control.",
			Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Bites: true, BiterCounters: 1}}}},
		{Label: "Exile target artifact or enchantment."},
	}}
	return c
}

func charmBite(t *testing.T, biter, victim, label string) legal.Move {
	t.Helper()
	m := castMove(t, 0, cardID(90), label)
	m.Params = mustJSON(t, map[string]any{"instance_id": cardID(90), "from_zone": "hand", "modes": []int{1},
		"targets": []map[string]any{{"kind": "card", "id": biter, "mode": 0, "slot": 0}, {"kind": "card", "id": victim, "mode": 0, "slot": 1}}})
	return m
}

// charmBoard is bot136's seed 1361006, turn 8 (selesnya-tokens): the bot's
// Trostani (2/5); the opponent's 4/4 Beast token and Grumgully, the
// Generous (3/3). Trostani with its counter deals 3.
func charmBoard(t *testing.T) aiseat.Input {
	t.Helper()
	beast := creature(cardID(10), 1, "Beast", 4, 4)
	beast.IsToken = true
	bf := append([]protocol.CardView{
		creature(cardID(1), 0, "Trostani, Selesnya's Voice", 2, 5, withCost("{3}{G}{W}")),
		beast,
		creature(cardID(11), 1, "Grumgully, the Generous", 3, 3, withCost("{1}{R}{G}")),
	}, manaLands(3, 0, 100)...)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(archdruidsCharm())), newSeat(1)},
		withBattlefield(bf...), withTurn(8, 0, "precombat_main"))
	return input(0, v, passMove(0), charmBite(t, cardID(1), cardID(10), charmAtBeast), charmBite(t, cardID(1), cardID(11), charmAtGrumgully))
}

func noBiterCounters(c *heuristic.Config) { c.PriceBiterCounters = false }

// With the counter Trostani's 3 kills Grumgully and chips the 4/4 Beast:
// the Grumgully pick is priced over the Beast's. Off, 2 damage kills
// neither.
func TestACounterThenBiteReadsTheGrownPower(t *testing.T) {
	in := charmBoard(t)
	beast, grum := castPrice(t, in, charmAtBeast, nil), castPrice(t, in, charmAtGrumgully, nil)
	if grum <= beast+1 {
		t.Errorf("Grumgully's bite is priced %.2f and the Beast's %.2f; want the kill well over the chip", grum, beast)
	}
	offGrum := castPrice(t, in, charmAtGrumgully, noBiterCounters)
	if offGrum >= grum-1 {
		t.Errorf("with the switch off Grumgully's bite is priced %.2f, on %.2f; the test no longer shows the counter", offGrum, grum)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == charmAtBeast {
		t.Errorf("the heuristic bit the 4/4 Beast with a 3-power Trostani")
	}
	t.Logf("on: Beast %.2f Grumgully %.2f; off: Grumgully %.2f", beast, grum, offGrum)
}
