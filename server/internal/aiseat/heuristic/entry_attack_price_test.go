package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// entry_attack_price_test.go is #7552 (Config.PriceEntryAttacks): what a
// creature put onto the battlefield attacking attacks is priced as an attack.

// withPutAttackerChoice asks seat 0 what atk attacks, as Arthur, Marigold
// Knight does: seat 1 is offered first.
func withPutAttackerChoice(atk *protocol.CardView, more ...protocol.PickOptionView) viewOpt {
	return withChoice(protocol.PendingChoiceView{
		ID: entryAttackChoiceID, Kind: "option_pick", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
		Count: 1, Reason: "Arthur, Marigold Knight — what does it attack?", ControlPurpose: "attack", Subject: atk,
		PickOptions: append([]protocol.PickOptionView{
			{Label: "Attack Seat1", Player: seatID(1).String()},
			{Label: "Attack Seat2", Player: seatID(2).String()},
		}, more...),
	})
}

func TestAPutAttackerIsPricedAsAnAttack(t *testing.T) {
	calligrapher := creature(cardID(1), 0, "Combat Calligrapher", 3, 3)
	big := []protocol.CardView{creature(cardID(2), 1, "Yuma, Proud Protector", 13, 13), creature(cardID(3), 1, "Evolution Sage", 9, 8)}
	arthur := creature(cardID(4), 0, "Arthur, Marigold Knight", 4, 5, attacking(2))
	for _, tc := range []struct {
		name  string
		seats []protocol.PlayerView
		board []protocol.CardView
		want  string
	}{
		{"not into the blocker that eats it, whoever has less life",
			[]protocol.PlayerView{newSeat(0), newSeat(1, withLife(14)), newSeat(2, withLife(21))}, big, "attack seat 2"},
		{"at the open seat with the least life",
			[]protocol.PlayerView{newSeat(0), newSeat(1, withLife(29)), newSeat(2, withLife(25))}, nil, "attack seat 2"},
		{"at the seat it finishes beside the attackers already there",
			[]protocol.PlayerView{newSeat(0), newSeat(1, withLife(5)), newSeat(2, withLife(7))}, []protocol.CardView{arthur}, "attack seat 2"},
		{"not at a seat those attackers kill without it",
			[]protocol.PlayerView{newSeat(0), newSeat(1, withLife(30)), newSeat(2, withLife(4))}, []protocol.CardView{arthur}, "attack seat 1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := newView(tc.seats, withBattlefield(tc.board...), withPutAttackerChoice(&calligrapher))
			in := input(0, v, entryAttackMoves(t)...)
			if got := chose(t, in, decide(t, heuristic.New(), in)); got != tc.want {
				t.Errorf("went to %q, want %q", got, tc.want)
			}
		})
	}
}

// The window data53 found (seed 7574002): the first listed opponent has the
// 13/13 and the 9/8 untapped. The switch off sends the creature there.
func TestPriceEntryAttacksOffKeepsTheFirstDefender(t *testing.T) {
	calligrapher := creature(cardID(1), 0, "Combat Calligrapher", 3, 3)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(14)), newSeat(2, withLife(21))},
		withBattlefield(creature(cardID(2), 1, "Yuma, Proud Protector", 13, 13)), withPutAttackerChoice(&calligrapher))
	in := input(0, v, entryAttackMoves(t)...)
	off := heuristic.DefaultConfig()
	off.PriceEntryAttacks = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "attack seat 1" {
		t.Errorf("switch off: went to %q, want the first defender", got)
	}
	if heuristic.BaselineConfig().PriceEntryAttacks || !heuristic.DefaultConfig().PriceEntryAttacks {
		t.Error("want PriceEntryAttacks on in DefaultConfig and off in BaselineConfig")
	}
}

// Without its attacker (a token not yet made) the least life decides.
func TestAPutAttackerWithNoSubjectGoesAtTheLeastLife(t *testing.T) {
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2, withLife(9))}, withPutAttackerChoice(nil))
	in := input(0, v, entryAttackMoves(t)...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "attack seat 2" {
		t.Errorf("went to %q, want the seat at 9", got)
	}
}
