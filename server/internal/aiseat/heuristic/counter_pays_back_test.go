package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_pays_back_test.go is Config.CounterPaysBack (#7977): a counter
// priced net of what it hands the countered spell's controller.

func withoutCounterPaysBack() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.CounterPaysBack = false
	return heuristic.NewWithConfig(c)
}

// paying is counter with its spell target declared to return r.
func paying(counter protocol.CardView, r protocol.TargetReturnView) protocol.CardView {
	counter.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}, Targets: &[]protocol.TargetPurposeView{{Slot: 0, Returns: &r}}}
	return counter
}

// paybackTable is four seats with seat 1's `cast` on the stack aimed at
// `targets`, the bot (seat 0) at `life` holding `counter` with two lands
// up, and each opponent holding `hand` cards.
func paybackTable(t *testing.T, counter, cast protocol.CardView, targets []protocol.TargetRefView, life, hand int, board ...protocol.CardView) aiseat.Input {
	t.Helper()
	item := protocol.StackItemView{
		ID: "item-" + cast.InstanceID, Kind: "spell", Controller: cast.Controller,
		SourceCardID: cast.InstanceID, Targets: targets,
	}
	me := newSeat(0, withHand(counter))
	me.Life = life
	v := newView(
		[]protocol.PlayerView{me, newSeat(1, withHandCount(hand)), newSeat(2, withHandCount(hand)), newSeat(3, withHandCount(hand))},
		withBattlefield(append(board, manaLands(2, 0, 100)...)...),
		withStack(cast), withStackItems(item),
		withTurn(9, 1, "precombat_main"),
	)
	return input(0, v, passMove(0), castMove(t, 0, counter.InstanceID, "Counter it", cardTarget(cast.InstanceID)))
}

// bot74's 7400403 turn 11: Swan Song on a Lightning Bolt at the bot's
// face at 28 life gives the Bolt's caster a 2/2 flier for 3 life the bot
// can spare.
func TestSwanSongKeptOffABoltAtAHealthyFace(t *testing.T) {
	swan := paying(spell(cardID(1), 0, "Swan Song", "{U}"), protocol.TargetReturnView{CreatureTokens: 1, TokenPower: 2, TokenToughness: 2})
	bolt := spell(cardID(30), 1, "Lightning Bolt", "{R}")
	// The catalog row's own declaration: 3 damage to its target (#8571
	// prices a player target that declares nothing by its mana value).
	bolt.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Damage: 3}}}
	in := paybackTable(t, swan, bolt, []protocol.TargetRefView{{Kind: "player", ID: seatID(0).String()}}, 28, 2)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to take the 3 and keep Swan Song", got)
	}
	if got := chose(t, in, decide(t, withoutCounterPaysBack(), in)); got == "Pass priority" {
		t.Errorf("with CounterPaysBack off the heuristic passed; the test no longer shows #7977")
	}
}

// bot74's 7400402 turn 14: Arcane Denial on an Equipment draws an
// empty-handed caster two cards.
func TestArcaneDenialKeptOffAnEquipmentForAnEmptyHand(t *testing.T) {
	denial := paying(spell(cardID(1), 0, "Arcane Denial", "{1}{U}"), protocol.TargetReturnView{Draws: 2})
	blade := spell(cardID(30), 1, "Hero's Blade", "{2}")
	blade.TypeLine = "Artifact — Equipment"
	// #9287: seat 1 leads the table, so the counter takes LeaderBoost.
	in := paybackTable(t, denial, blade, nil, 32, 0, creature(cardID(31), 1, "Craw Wurm", 6, 4))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to keep Arcane Denial", got)
	}
	if got := chose(t, in, decide(t, withoutCounterPaysBack(), in)); got == "Pass priority" {
		t.Errorf("with CounterPaysBack off the heuristic passed; the test no longer shows #7977")
	}
}

// A threat is still worth the payment: Swan Song's Bird for a wipe of
// the bot's board.
func TestSwanSongStillCountersAWipeOfTheBotsBoard(t *testing.T) {
	swan := paying(spell(cardID(1), 0, "Swan Song", "{U}"), protocol.TargetReturnView{CreatureTokens: 1, TokenPower: 2, TokenToughness: 2})
	mine := []protocol.CardView{
		creature(cardID(10), 0, "Angel", 4, 4, keywords("flying")),
		creature(cardID(11), 0, "Knight", 3, 3, keywords("first_strike")),
	}
	in := paybackTable(t, swan, opponentWrath(), nil, 30, 4, mine...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Counter it" {
		t.Errorf("the heuristic chose %q, want Swan Song on the wipe", got)
	}
}
