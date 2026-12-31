package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ready_sweep_body_test.go pins #10427 (held_sweep_body.go,
// readySweepBodyCost): a body is not cast into the bot's own ready
// Nevinyrral's Disk. judged164 seed 16410003, round 6, in small: the bot
// cast Dragon Tempest beside its Disk, then used the Disk and destroyed
// the Tempest.

func readyDiskWindow(t *testing.T, foes ...protocol.CardView) (protocol.GameView, []legal.Move) {
	t.Helper()
	disk := protocol.CardView{
		InstanceID: cardID(30), Name: "Nevinyrral's Disk",
		Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Artifact", ManaCost: "{4}", KnownByYou: true,
		ActivatedAbilities: []protocol.ActivatedAbilityView{
			{Index: 0, Ref: "own:0", Label: diskRow,
				Purpose: &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "destroy"}}},
		},
	}
	body := creature(cardID(41), 0, "Hill Giant", 4, 4, commander(), withCost("{3}{R}"))
	board := append(mountains(6, 40), disk)
	board = append(board, foes...)
	for i := range board[:6] {
		board[i].Colors = nil
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(body)), newSeat(1, withLife(30)), newSeat(2, withLife(30)), newSeat(3, withLife(30))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), activate(t, 0, disk.InstanceID, "Nevinyrral's Disk: "+diskRow, nil),
		castMove(t, 0, body.InstanceID, "Hill Giant")}
	return v, moves
}

func readyDiskPolicy(on bool) *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.HeldSweepChargesBody = on
	return heuristic.NewWithConfig(cfg)
}

func bigFoes() []protocol.CardView {
	return []protocol.CardView{
		creature(cardID(60), 1, "Centaur Courser", 3, 3),
		creature(cardID(61), 2, "Trained Armodon", 3, 3),
	}
}

func TestABodyIsNotCastIntoItsOwnReadyDisk(t *testing.T) {
	v, moves := readyDiskWindow(t, bigFoes()...)
	if i, why := decideOn(t, readyDiskPolicy(false), v, moves...); i != 2 {
		t.Skipf("switch off: chose %q (%s), not the body; the test no longer shows the difference", moves[i].Label, why)
	}
	if i, why := decideOn(t, readyDiskPolicy(true), v, moves...); i != 1 {
		t.Errorf("chose %q (%s), want the Disk before the body it would destroy", moves[i].Label, why)
	}
}

func TestAReadyDiskChargesOnlyWhatItTakes(t *testing.T) {
	// Nothing worth sweeping: the Disk is not worth using, and the body is
	// cast either way.
	v, moves := readyDiskWindow(t, creature(cardID(60), 1, "Grizzly Bears", 2, 2))
	on, _ := decideOn(t, readyDiskPolicy(true), v, moves...)
	off, _ := decideOn(t, readyDiskPolicy(false), v, moves...)
	if on != off || on != 2 {
		t.Errorf("one Bear: chose %q on and %q off, want the body both ways", moves[on].Label, moves[off].Label)
	}
	// A sweep that takes only the opponents' creatures charges nothing.
	v, moves = readyDiskWindow(t, bigFoes()...)
	for i := range v.Battlefield.Cards {
		if c := &v.Battlefield.Cards[i]; c.Name == "Nevinyrral's Disk" {
			c.ActivatedAbilities[0].Purpose.Sweep.OpponentsOnly = true
		}
	}
	on, _ = decideOn(t, readyDiskPolicy(true), v, moves...)
	off, _ = decideOn(t, readyDiskPolicy(false), v, moves...)
	if on != off {
		t.Errorf("one-sided sweep: the switch changed the pick from %q to %q", moves[off].Label, moves[on].Label)
	}
	// With the Disk tapped (not on offer), nothing is charged.
	v, moves = readyDiskWindow(t, bigFoes()...)
	moves = []legal.Move{moves[0], moves[2]}
	if i, why := decideOn(t, readyDiskPolicy(true), v, moves...); i != 1 {
		t.Errorf("Disk not on offer: chose %q (%s), want the body", moves[i].Label, why)
	}
}
