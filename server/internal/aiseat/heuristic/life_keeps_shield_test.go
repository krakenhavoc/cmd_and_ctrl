package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// life_keeps_shield_test.go covers Config.LifeKeepsShield (#9985): the
// life Sylvan Library asks to keep a card is paid when the card is the
// shield against a lethal attack.

const keptShield = "kept-shield"

// sylvanShieldBoard is look24's seed 2424100 window, round 7: the bot's
// draw step at `life`, Sylvan Library asking about the card `kept` (with
// two Bears beside it in hand), `mana` Mountains, and `attackers` 4/4s on
// the opponent's side.
func sylvanShieldBoard(t *testing.T, life, mana, attackers int, kept protocol.CardView) (protocol.GameView, []legal.Move) {
	t.Helper()
	hand := []protocol.CardView{kept, creature(cardID(201), 0, "Bear", 2, 2), creature(cardID(202), 0, "Bear", 2, 2)}
	board := lands(mana)
	for i := range attackers {
		board = append(board, creature(cardID(300+i), 1, "Beast", 4, 4))
	}
	const id = "sylvan-keep"
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life), withHand(hand...)), newSeat(1)},
		withTurn(25, 0, "draw"), withBattlefield(board...),
		withChoice(protocol.PendingChoiceView{
			ID: id, Kind: "confirm", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(), Count: 1,
			Reason: "Sylvan Library — " + kept.Name + ": pay 4 life to keep it?", AcceptLabel: "Pay 4 life", DeclineLabel: "Put it on top",
			LifeCost: 4, AcceptKeepsCard: true,
		}))
	yes := choiceMove(t, 0, id, "Pay 4 life", map[string]any{"apply": true})
	yes.Cost = payLife(4)
	decline := choiceMove(t, 0, id, "Put it on top", map[string]any{"apply": false})
	return v, []legal.Move{yes, decline}
}

func withoutLifeKeepsShield() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.LifeKeepsShield = false
	return c
}

// sylvanShieldPick is the answer the default heuristic and the one
// without the switch give.
func sylvanShieldPick(t *testing.T, v protocol.GameView, moves []legal.Move) (on, off string) {
	t.Helper()
	in := input(0, v, moves...)
	on = chose(t, in, decide(t, heuristic.New(), in))
	off = chose(t, in, decide(t, heuristic.NewWithConfig(withoutLifeKeepsShield()), in))
	return on, off
}

// Seed 2424100, round 7: at 8 life facing 12 power, Teferi's Protection
// went back on top and the bot died to the next swing.
func TestSylvanLibraryKeepsTheShieldAgainstALethalAttack(t *testing.T) {
	v, moves := sylvanShieldBoard(t, 8, 6, 3, shield(keptShield))
	on, off := sylvanShieldPick(t, v, moves)
	if on != "Pay 4 life" {
		t.Errorf("chose %q, want Pay 4 life: put back, the shield is drawn after the attack that kills", on)
	}
	if off != "Put it on top" {
		t.Errorf("switch off chose %q; the test no longer shows the difference", off)
	}
}

// Every condition the keep needs leaves the price as it was when it fails.
func TestSylvanLibraryShieldKeepNeedsEveryCondition(t *testing.T) {
	sorcery := shield(keptShield)
	sorcery.TypeLine = "Sorcery"
	noPrevent := shield(keptShield)
	noPrevent.Purpose = &protocol.PurposeView{Answers: &[]string{"survive", "protect"}}
	cases := []struct {
		name                  string
		life, mana, attackers int
		kept                  protocol.CardView
	}{
		{"no lethal attack coming", 8, 6, 1, shield(keptShield)},
		{"a sorcery-speed shield", 8, 6, 3, sorcery},
		{"a shield that prevents no damage", 8, 6, 3, noPrevent},
		{"no mana to cast it", 8, 2, 3, shield(keptShield)},
		{"the life paid is the last", 4, 6, 3, shield(keptShield)},
	}
	for _, tc := range cases {
		v, moves := sylvanShieldBoard(t, tc.life, tc.mana, tc.attackers, tc.kept)
		if on, off := sylvanShieldPick(t, v, moves); on != off {
			t.Errorf("%s: chose %q, and %q with the switch off; want the same", tc.name, on, off)
		}
	}
}

// Fair play: the card is found in the bot's own hand only. An unseen card
// in the opponent's hand, and an opponent's seen copy of the shield, are
// never read.
func TestSylvanLibraryShieldKeepReadsOnlyTheBotsHand(t *testing.T) {
	v, moves := sylvanShieldBoard(t, 8, 6, 3, creature(cardID(250), 0, "Teferi's Protection", 2, 2))
	tp := shield(cardID(251))
	tp.Controller, tp.Owner = seatID(1).String(), seatID(1).String()
	v.Seats[1].Hand = protocol.ZoneView{Kind: "hand", Owner: seatID(1).String(), Count: 2,
		Cards: []protocol.CardView{tp, {InstanceID: cardID(252), Owner: seatID(1).String()}}}
	if on, off := sylvanShieldPick(t, v, moves); on != off {
		t.Errorf("chose %q, and %q with the switch off: the keep read a card outside the bot's hand", on, off)
	}
}
