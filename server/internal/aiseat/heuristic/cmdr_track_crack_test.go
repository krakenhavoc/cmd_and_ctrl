package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cmdr_track_crack_test.go — #10015 (Config.CrackBackCommanderTrack):
// the crack-back weighs a commander's hit on its way to 21.

func noCmdrTrack() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.CrackBackCommanderTrack = false
	return heuristic.NewWithConfig(cfg)
}

// judged131's seed 13110401, round 14, in small: the bot is on 28 with 13
// commander damage from Stella Lee, Wild Card (4 power). Ulalek, Fused
// Atrocity (2/5) is its only creature and blocks her for no loss.
// Attacking with it for 2 lets her hit take the track to 17; it stays
// home. With a fresh Stella (no commander damage yet) the attack is the
// same as before.
func TestTheLoneBlockerStaysHomeOnTheCommanderTrack(t *testing.T) {
	// She swung last turn, so she is tapped through the bot's turn.
	stella := creature(cardID(60), 1, "Stella Lee, Wild Card", 4, 3, commander())
	stella.Tapped = true
	build := func(dealt int) (protocol.GameView, []legal.Move) {
		me := newSeat(0, withLife(28), func(p *protocol.PlayerView) {
			p.CommanderDamage = map[string]int{stella.InstanceID: dealt}
		})
		v := newView([]protocol.PlayerView{me, newSeat(1, withLife(22))},
			withBattlefield(
				creature(cardID(10), 0, "Ulalek, Fused Atrocity", 2, 5, commander()),
				stella,
			), withTurn(28, 0, "declare_attackers"))
		return v, []legal.Move{passMove(0), attackMove(t, 0, cardID(10), 1)}
	}
	v, moves := build(13)
	in := input(0, v, moves...)
	d := decide(t, heuristic.New(), in)
	if d.Index != 0 {
		t.Fatalf("sent Ulalek at 13 commander damage from Stella: %s", d.Reason)
	}
	v, moves = build(13)
	in = input(0, v, moves...)
	off := decide(t, noCmdrTrack(), in)
	if off.Index != 1 {
		t.Errorf("with CrackBackCommanderTrack off Ulalek should attack as on develop: %q %s", in.Moves[off.Index].Label, off.Reason)
	}
	v, moves = build(0)
	in = input(0, v, moves...)
	if on, base := decide(t, heuristic.New(), in), decide(t, noCmdrTrack(), input(0, v, moves...)); on.Index != base.Index {
		t.Errorf("a fresh commander changed the attack: on %q, off %q", in.Moves[on.Index].Label, in.Moves[base.Index].Label)
	}
	// At 5 (16 left of 28 life) the track isn't read yet: as off.
	v, moves = build(5)
	in = input(0, v, moves...)
	if on, base := decide(t, heuristic.New(), in), decide(t, noCmdrTrack(), input(0, v, moves...)); on.Index != base.Index {
		t.Errorf("at 5 commander damage the attack changed: on %q, off %q", in.Moves[on.Index].Label, in.Moves[base.Index].Label)
	}
	// At 9 (12 left, the issue's round 14) it is: Ulalek stays home.
	v, moves = build(9)
	in = input(0, v, moves...)
	if d := decide(t, heuristic.New(), in); d.Index != 0 {
		t.Errorf("sent Ulalek at 9 commander damage from Stella: %s", d.Reason)
	}
	if heuristic.BaselineConfig().CrackBackCommanderTrack || !heuristic.DefaultConfig().CrackBackCommanderTrack {
		t.Error("want CrackBackCommanderTrack on in DefaultConfig and off in BaselineConfig")
	}
}
