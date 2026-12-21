package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cmdr_crack_test.go — #7055 (Config.CrackBackCommanderDamage): the
// crack-back counts commander damage.

func noCrackCmdr() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.CrackBackCommanderDamage = false
	return heuristic.NewWithConfig(cfg)
}

// data19 56307 A, turn 26, in small: the bot is on 16 with 18 commander
// damage from Aurelia, the Law Above (a 5/5 flier). Valgavoth (9/9
// flier) is its only flying blocker. Attacking with it lets the next
// Aurelia hit kill at 25 life; it stays home.
func TestLoneFlyingBlockerStaysHomeAtLethalCommanderDamage(t *testing.T) {
	aurelia := creature(cardID(60), 1, "Aurelia, the Law Above", 5, 5, keywords("flying"), commander())
	build := func() (protocol.GameView, []legal.Move) {
		me := newSeat(0, withLife(16), func(p *protocol.PlayerView) {
			p.CommanderDamage = map[string]int{aurelia.InstanceID: 18}
		})
		v := newView([]protocol.PlayerView{me, newSeat(1, withLife(14)), newSeat(2, withLife(30))},
			withBattlefield(
				creature(cardID(10), 0, "Valgavoth, Harrower of Souls", 9, 9, keywords("flying")),
				creature(cardID(11), 0, "Bear", 2, 2),
				aurelia,
				creature(cardID(61), 1, "Spirit", 1, 1),
				creature(cardID(70), 2, "Wall", 0, 8, keywords("defender")),
			), withTurn(26, 0, "declare_attackers"))
		return v, []legal.Move{passMove(0),
			attackMove(t, 0, cardID(10), 1), attackMove(t, 0, cardID(10), 2),
			attackMove(t, 0, cardID(11), 1), attackMove(t, 0, cardID(11), 2),
		}
	}
	v, moves := build()
	in := input(0, v, moves...)
	d := decide(t, heuristic.New(), in)
	if d.Index == 1 || d.Index == 2 {
		t.Fatalf("sent Valgavoth at 18 commander damage from Aurelia: %s", d.Reason)
	}
	t.Logf("on: %q %s", in.Moves[d.Index].Label, d.Reason)
	v, moves = build()
	in = input(0, v, moves...)
	if d := decide(t, noCrackCmdr(), in); d.Index != 1 && d.Index != 2 {
		t.Errorf("with CrackBackCommanderDamage off the bot should send Valgavoth as before: %q %s", in.Moves[d.Index].Label, d.Reason)
	}
}
