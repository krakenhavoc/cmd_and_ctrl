package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// dead_wipe_test.go pins Config.DeadWipeKeepShare (#6636,
// judged-9dcccd09-1411-s1): a wipe that would cost the bot more than its
// opponents is the card it discards, not a cheaper live answer.

func wipeDiscard(t *testing.T, mine, theirs int) (string, string) {
	t.Helper()
	wipe := sorcery(cardID(1), 0, "Day of Judgment", "{2}{W}{W}", nil)
	wipe.Purpose = &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "destroy"}}
	torment := spell(cardID(2), 0, "Withering Torment", "{2}{B}")
	cards := []protocol.CardView{wipe, torment}
	var bf []protocol.CardView
	for i := 0; i < 5; i++ {
		bf = append(bf, manaLand(cardID(20+i), 0, "Plains", "Basic Land — Plains", "{W}"))
	}
	for i := 0; i < mine; i++ {
		bf = append(bf, creature(cardID(40+i), 0, "Soldier", 3, 3))
	}
	for i := 0; i < theirs; i++ {
		bf = append(bf, creature(cardID(60+i), 1, "Beast", 3, 3))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(cards...)), newSeat(1)},
		withBattlefield(bf...), withTurn(26, 0, "cleanup"))
	in := input(0, v)
	for i := range cards {
		in.Moves = append(in.Moves, discardMove(t, 0, "discard "+cards[i].Name, cards[i].InstanceID))
	}
	off := heuristic.DefaultConfig()
	off.DeadWipeKeepShare = 0
	return chose(t, in, decide(t, heuristic.New(), in)), chose(t, in, decide(t, heuristic.NewWithConfig(off), in))
}

func TestTheDiscardGivesUpAWipeThatWouldHitOurOwnBoard(t *testing.T) {
	on, off := wipeDiscard(t, 4, 0)
	if on != "discard Day of Judgment" {
		t.Errorf("leading the board, chose %q; want the wipe discarded", on)
	}
	if off != "discard Withering Torment" {
		t.Errorf("knob off chose %q; want the cheaper spell, the pre-round-6 price", off)
	}
}

func TestTheDiscardKeepsAWipeWhileBehindOnBoard(t *testing.T) {
	if on, _ := wipeDiscard(t, 0, 4); on != "discard Withering Torment" {
		t.Errorf("behind on board, chose %q; want the wipe kept", on)
	}
}
