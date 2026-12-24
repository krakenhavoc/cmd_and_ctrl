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

// #7840, data69 seed 9969407 turn 5: group-hug cast its own Alexios,
// then Path to Exile at it over Path at an opponent's Y'shtola. Alexios
// can't attack its owner, so one the bot owns never comes back at it.
func TestAlexiosTheBotOwnsIsNotItsOwnRemovalTarget(t *testing.T) {
	alexios := creature(cardID(1), 0, "Alexios, Deimos of Kosmos", 4, 4, keywords("trample"))
	alexios.SummoningSick = true
	alexios.Purpose = &protocol.PurposeView{ControlPassesEachUpkeep: true}
	yshtola := creature(cardID(2), 1, "Y'shtola, Night's Blessed", 2, 4)
	path := spell(cardID(20), 0, "Path to Exile", "{W}")
	path.TypeLine = "Instant"
	answers := []string{"remove"}
	path.Purpose = &protocol.PurposeView{Answers: &answers}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(31), withHand(path)), newSeat(1, withLife(36)), newSeat(2, withLife(27)), newSeat(3, withLife(43))},
		withBattlefield(append([]protocol.CardView{alexios, yshtola}, manaLands(1, 0, 100)...)...),
		withTurn(5, 0, "precombat_main"),
	)
	const label = "Path on Alexios"
	in := input(0, v, passMove(0),
		castMove(t, 0, cardID(20), label, cardTarget(alexios.InstanceID)),
		castMove(t, 0, cardID(20), "Path on Y'shtola", cardTarget(yshtola.InstanceID)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == label {
		t.Fatalf("chose %q: Path at the bot's own Alexios", got)
	}
	cfg := heuristic.DefaultConfig()
	cfg.PassingControlSparesOwner = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); got != label {
		t.Fatalf("without the switch chose %q, want Path on Alexios; the test no longer shows the difference", got)
	}
}

// #7840, data69 seed 9969407 turn 6: the bot's own Alexios passed to an
// opponent at that player's upkeep, and the bot cast Path to Exile at it
// (+10.62, over Path at Y'shtola +2.12). It can't attack the bot and
// comes back to it, so it is still the bot's.
func TestAlexiosTheBotOwnsIsItsOwnWhileAnOpponentHoldsIt(t *testing.T) {
	alexios := creature(cardID(1), 3, "Alexios, Deimos of Kosmos", 5, 5, keywords("trample"))
	alexios.Owner = seatID(0).String()
	alexios.Purpose = &protocol.PurposeView{ControlPassesEachUpkeep: true}
	alexios.AttackTargetRestrictions = []protocol.AttackTargetRestrictionView{{Player: seatID(0).String()}}
	yshtola := creature(cardID(2), 2, "Y'shtola, Night's Blessed", 2, 4)
	path := spell(cardID(20), 0, "Path to Exile", "{W}")
	path.TypeLine = "Instant"
	answers := []string{"remove"}
	path.Purpose = &protocol.PurposeView{Answers: &answers}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(31), withHand(path)), newSeat(1, withLife(36)), newSeat(2, withLife(27)), newSeat(3, withLife(43))},
		withBattlefield(append([]protocol.CardView{alexios, yshtola}, manaLands(1, 0, 100)...)...),
		withTurn(6, 3, "end"),
	)
	const label = "Path on Alexios"
	in := input(0, v, passMove(0),
		castMove(t, 0, cardID(20), label, cardTarget(alexios.InstanceID)),
		castMove(t, 0, cardID(20), "Path on Y'shtola", cardTarget(yshtola.InstanceID)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == label {
		t.Fatalf("chose %q: Path at the bot's own Alexios an opponent holds", got)
	}
	cfg := heuristic.DefaultConfig()
	cfg.PassingControlSparesOwner = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); got != label {
		t.Fatalf("without the switch chose %q, want Path on Alexios; the test no longer shows the difference", got)
	}
}
