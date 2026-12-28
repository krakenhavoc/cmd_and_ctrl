package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// player_harm_own_loss_test.go is Config.PlayerHarmOwnLossDeclared
// (#9682): a discard cast whose other mode removes the bot's own
// permanent keeps the declared price, not #8571's proxy.

// kolaghansCommand is Kolaghan's Command as the catalog declares it: "remove" on
// the card, a discard and a damage purpose on two modes, and none on
// "Destroy target artifact."
func kolaghansCommand(id string) protocol.CardView {
	c := spell(id, 0, "Kolaghan's Command", "{1}{B}{R}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	c.Modes = &protocol.ModeSpecView{Min: 2, Max: 2, Options: []protocol.ModeOptionView{
		{Label: "Return target creature card from your graveyard to your hand."},
		{Label: "Target player discards a card.", Purpose: &protocol.PurposeView{
			Targets: &[]protocol.TargetPurposeView{{Discards: 1}}}},
		{Label: "Destroy target artifact."},
		{Label: "Kolaghan's Command deals 2 damage to any target.", Purpose: &protocol.PurposeView{
			Targets: &[]protocol.TargetPurposeView{{Damage: 2}}}},
	}}
	return c
}

// commandMove casts it for the discard at seat 1 and mode `second` at
// `target` (a card id, or "" for seat 1).
func commandMove(t *testing.T, id, label string, second int, target string) legal.Move {
	m := castMove(t, 0, id, label)
	pick := map[string]any{"kind": "player", "id": seatID(1).String(), "mode": 1}
	if target != "" {
		pick = map[string]any{"kind": "card", "id": target, "mode": 1}
	}
	m.Params = mustJSON(t, map[string]any{"instance_id": id, "from_zone": "hand", "modes": []int{1, second},
		"targets": []map[string]any{{"kind": "player", "id": seatID(1).String()}, pick}})
	return m
}

// commandTable is arena seed 14060206's turn 5, heads-up: the bot's own
// Treasure is the only artifact, and the opponent holds five cards.
func commandTable(t *testing.T, theirs bool) (aiseat.Input, string, string) {
	t.Helper()
	id := cardID(20)
	mine := treasure(cardID(1), 0)
	bf := append([]protocol.CardView{mine}, manaLands(4, 0, 100)...)
	target := mine.InstanceID
	if theirs {
		ring := solRing(cardID(2), 1)
		bf = append(bf, ring)
		target = ring.InstanceID
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(kolaghansCommand(id))), newSeat(1, withHandCount(5))},
		withBattlefield(bf...),
		withTurn(5, 0, "precombat_main"),
	)
	const destroy, burn = "discard and destroy the artifact", "discard and 2 damage at the opponent"
	return input(0, v, passMove(0),
		commandMove(t, id, destroy, 2, target),
		commandMove(t, id, burn, 3, "")), destroy, burn
}

// The bot doesn't destroy its own Treasure for the discard. With the switch
// off it does, as it did in the game.
func TestKolaghansCommandDoesNotDestroyItsOwnTreasure(t *testing.T) {
	in, destroy, _ := commandTable(t, false)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == destroy {
		t.Errorf("the heuristic chose %q: it destroys its own Treasure", got)
	}
	off := heuristic.DefaultConfig()
	off.PlayerHarmOwnLossDeclared = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != destroy {
		t.Errorf("with PlayerHarmOwnLossDeclared off the heuristic chose %q; the test no longer shows the difference", got)
	}
	if on, offV := rankValue(t, heuristic.New(), in, destroy), rankValue(t, heuristic.NewWithConfig(off), in, destroy); on >= offV {
		t.Errorf("destroying its own Treasure priced %.2f, want below the %.2f the proxy gave it", on, offV)
	}
}

// An opponent's artifact is priced as before.
func TestKolaghansCommandAtAnOpposingArtifactIsUnchanged(t *testing.T) {
	in, destroy, burn := commandTable(t, true)
	off := heuristic.DefaultConfig()
	off.PlayerHarmOwnLossDeclared = false
	for _, lbl := range []string{destroy, burn} {
		if on, offV := rankValue(t, heuristic.New(), in, lbl), rankValue(t, heuristic.NewWithConfig(off), in, lbl); on != offV {
			t.Errorf("%q priced %.3f, want %.3f as before", lbl, on, offV)
		}
	}
}
