package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// passing_damage_test.go is #6924's Config.KeepAnswerForPassing: an
// answer in hand that can remove the Alexios the bot holds is kept at
// the damage Alexios will deal the bot once it passes on.

// heldAlexios is Alexios, Deimos of Kosmos at power/toughness, owned by
// seat 2 and held by the bot (seat 0), as the view shows it: the
// catalog's ControlPassesEachUpkeep and its "can't attack its owner".
func heldAlexios(id string, power, toughness int) protocol.CardView {
	a := creature(id, 0, "Alexios, Deimos of Kosmos", power, toughness, keywords("trample"))
	a.Owner = seatID(2).String()
	a.Purpose = &protocol.PurposeView{ControlPassesEachUpkeep: true}
	a.AttackTargetRestrictions = []protocol.AttackTargetRestrictionView{{Player: seatID(2).String()}}
	return a
}

// deadlyRollick is the instant answer whose legal targets include ids.
func deadlyRollick(id string, ids ...string) protocol.CardView {
	c := spell(id, 0, "Deadly Rollick", "{3}{B}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	c.LegalTargets = &protocol.LegalTargetsView{Cards: ids, Min: 1, Max: 1}
	return c
}

// rollickDiscard is the cleanup discard of E 13028 sw: the bot holds an
// Alexios of power `power`, Deadly Rollick and `other`.
func rollickDiscard(t *testing.T, power int, other protocol.CardView) aiseat.Input {
	t.Helper()
	alexios := heldAlexios(cardID(10), power, power)
	cards := []protocol.CardView{deadlyRollick(cardID(1), alexios.InstanceID), other}
	bf := []protocol.CardView{alexios, creature(cardID(11), 1, "Beast", 3, 3)}
	for i := 0; i < 6; i++ {
		bf = append(bf, manaLand(cardID(20+i), 0, "Swamp", "Basic Land — Swamp", "{B}"))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(cards...), withLife(30)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(bf...), withTurn(20, 0, "cleanup"))
	in := input(0, v)
	for i := range cards {
		in.Moves = append(in.Moves, discardMove(t, 0, "discard "+cards[i].Name, cards[i].InstanceID))
	}
	return in
}

// E 13028 sw: holding a 9/9 Alexios at cleanup with Deadly Rollick and
// a 4/4 for four, the bot gives up the 4/4. With the switch off it gave
// up the one answer to the Alexios that hits it next.
func TestTheDiscardKeepsTheAnswerToAHeldAlexios(t *testing.T) {
	troll := creature(cardID(2), 0, "Troll", 4, 4)
	troll.ManaCost = "{3}{B}"
	in := rollickDiscard(t, 9, troll)
	off := heuristic.DefaultConfig()
	off.KeepAnswerForPassing = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "discard Deadly Rollick" {
		t.Fatalf("switch off chose %q; the test no longer shows the difference", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "discard Troll" {
		t.Errorf("holding Alexios, chose %q; want Deadly Rollick kept", got)
	}
}

// An answer that cannot reach the Alexios (it is not among its legal
// targets) keeps its old price.
func TestTheDiscardReadsTheAnswersLegalTargets(t *testing.T) {
	troll := creature(cardID(2), 0, "Troll", 4, 4)
	troll.ManaCost = "{3}{B}"
	in := rollickDiscard(t, 9, troll)
	in.View.Seats[0].Hand.Cards[0].LegalTargets.Cards = []string{cardID(11)}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "discard Deadly Rollick" {
		t.Errorf("chose %q; an answer that cannot target Alexios is not kept for it", got)
	}
}

// The damage is shared among the players each holder can attack, less
// Alexios' owner: at four players with seat 2 the owner, seats 1 and 3
// have one other target besides the bot (power/2 each) and seat 2 two.
func TestAnAlexiosTheBotOwnsKeepsNoAnswerForItself(t *testing.T) {
	troll := creature(cardID(2), 0, "Troll", 4, 4)
	troll.ManaCost = "{3}{B}"
	in := rollickDiscard(t, 9, troll)
	// The bot owns it: it can't attack the bot, so there is no damage to
	// keep an answer for. Before #7840 the removal price of the
	// opponent's threat it becomes still kept the answer; with
	// Config.PassingControlSparesOwner an Alexios the bot owns is its
	// own creature, never a threat to it, and the answer keeps its own
	// price, as with no Alexios.
	in.View.Battlefield.Cards[0].Owner = seatID(0).String()
	in.View.Battlefield.Cards[0].AttackTargetRestrictions = []protocol.AttackTargetRestrictionView{{Player: seatID(0).String()}}
	off := heuristic.DefaultConfig()
	off.PassingControlSparesOwner = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "discard Troll" {
		t.Errorf("switch off chose %q; the answer to a passing 9/9 was worth its removal price", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "discard Deadly Rollick" {
		t.Errorf("chose %q; an Alexios the bot owns is no threat to keep an answer for", got)
	}
}

// At 9 life a 5/5 Alexios' damage, not its removal price, keeps the
// answer: the 4/4 goes.
func TestTheDamageKeepsTheAnswerAtLowLife(t *testing.T) {
	troll := creature(cardID(2), 0, "Troll", 4, 4)
	troll.ManaCost = "{3}{B}"
	for _, tc := range []struct {
		life int
		want string
	}{{30, "discard Deadly Rollick"}, {9, "discard Troll"}} {
		in := rollickDiscard(t, 5, troll)
		in.View.Seats[0].Life = tc.life
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != tc.want {
			t.Errorf("at %d life chose %q, want %q", tc.life, got, tc.want)
		}
	}
}
