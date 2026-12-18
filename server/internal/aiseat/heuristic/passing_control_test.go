package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// passing_control_test.go — #6924: Alexios is the opponents' threat even
// while the bot holds it.

// beastWithin is Beast Within as the catalog declares it: destroy the
// pick, its controller gets a 3/3.
func beastWithin(id string) protocol.CardView {
	c := spell(id, 0, "Beast Within", "{2}{G}")
	c.TypeLine = "Instant"
	answers := []string{"remove"}
	c.Purpose = &protocol.PurposeView{Answers: &answers, Targets: &[]protocol.TargetPurposeView{{Slot: 0,
		Returns: &protocol.TargetReturnView{CreatureTokens: 1, TokenPower: 3, TokenToughness: 3}}}}
	return c
}

// E 13001 sw R10: the bot holds an 8/8 Alexios with Beast Within in
// hand at the end of an opponent's turn; the next upkeep Alexios passes
// on and attacks it. Beast Within on Alexios is cast; read as the bot's
// own creature, it was not.
func alexiosTable(t *testing.T) (aiseat.Input, string) {
	t.Helper()
	alexios := creature(cardID(1), 0, "Alexios, Deimos of Kosmos", 8, 8, keywords("trample"))
	alexios.Owner = seatID(2).String()
	alexios.Purpose = &protocol.PurposeView{ControlPassesEachUpkeep: true}
	bear := creature(cardID(2), 1, "Grizzly Bears", 2, 2)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(7), withHand(beastWithin(cardID(20)))), newSeat(1, withLife(30)), newSeat(2, withLife(30))},
		withBattlefield(append([]protocol.CardView{alexios, bear}, manaLands(3, 0, 100)...)...),
		withTurn(9, 2, "end"),
	)
	const label = "Beast Within on Alexios"
	return input(0, v, passMove(0),
		castMove(t, 0, cardID(20), label, cardTarget(alexios.InstanceID)),
		castMove(t, 0, cardID(20), "Beast Within on the Bears", cardTarget(bear.InstanceID))), label
}

func TestAlexiosHeldByTheBotIsRemovedBeforeItPassesOn(t *testing.T) {
	in, label := alexiosTable(t)
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != label {
		t.Fatalf("chose %q (%s), want Beast Within on Alexios", chose(t, in, d), d.Reason)
	}
	cfg := heuristic.DefaultConfig()
	cfg.PricePassingControl = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); got == label {
		t.Fatalf("without the price Beast Within also went at Alexios; the test no longer shows the difference")
	}
}
