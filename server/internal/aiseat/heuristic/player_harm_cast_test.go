package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// player_harm_cast_test.go is #8571's Config.PlayerHarmKeepsProxy: a cast
// that declares only a discard or a life loss for an opponent is priced as
// a spell aimed at a player, as an undeclared one is.

func harmPurpose(e protocol.TargetPurposeView) *protocol.PurposeView {
	return &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{e}}
}

// harmTable is the bot's precombat main with one sorcery in hand and mana
// for it, `opponents` opponents holding `cards` cards each at `life`.
func harmTable(t *testing.T, opponents, cards, life int, cost string, purpose *protocol.PurposeView) aiseat.Input {
	t.Helper()
	c := spell(cardID(1), 0, "Sorcery", cost)
	c.TypeLine = "Sorcery"
	c.Purpose = purpose
	seats := []protocol.PlayerView{newSeat(0, withHand(c))}
	for i := 1; i <= opponents; i++ {
		s := newSeat(i, withHandCount(cards))
		s.Life = life
		seats = append(seats, s)
	}
	v := newView(seats, withBattlefield(manaLands(8, 0, 100)...), withTurn(5, 0, "precombat_main"))
	return input(0, v, passMove(0),
		castMove(t, 0, c.InstanceID, "at an opponent", playerTarget(1)),
		castMove(t, 0, c.InstanceID, "at itself", playerTarget(0)))
}

func TestADeclaredDiscardOrDrainIsCast(t *testing.T) {
	off := heuristic.DefaultConfig()
	off.PlayerHarmKeepsProxy = false
	for _, tc := range []struct {
		name, cost string
		entry      protocol.TargetPurposeView
	}{
		{"Thoughtseize", "{B}", protocol.TargetPurposeView{Discards: 1}},
		{"Mind Rot", "{2}{B}", protocol.TargetPurposeView{Discards: 2}},
		{"Bump in the Night", "{B}", protocol.TargetPurposeView{LifeLoss: 3}},
	} {
		for _, opponents := range []int{1, 3} {
			in := harmTable(t, opponents, 4, 40, tc.cost, harmPurpose(tc.entry))
			if got := chose(t, in, decide(t, heuristic.New(), in)); got != "at an opponent" {
				t.Errorf("%s, %d opponents: the heuristic chose %q, want it cast at an opponent", tc.name, opponents, got)
			}
			if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "Pass priority" {
				t.Errorf("%s, %d opponents: with PlayerHarmKeepsProxy off the heuristic chose %q; the test no longer shows the difference", tc.name, opponents, got)
			}
		}
	}
}

// A discard takes nothing from an empty hand, and the card is kept. A
// drain does not read the hand.
func TestADiscardIsKeptForAHandWithCards(t *testing.T) {
	in := harmTable(t, 1, 0, 40, "{2}{B}", harmPurpose(protocol.TargetPurposeView{Discards: 2}))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("at an empty hand the heuristic chose %q, want Mind Rot kept", got)
	}
	in = harmTable(t, 1, 0, 40, "{B}", harmPurpose(protocol.TargetPurposeView{LifeLoss: 3}))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "at an opponent" {
		t.Errorf("at an empty hand the heuristic chose %q, want the drain cast", got)
	}
}
