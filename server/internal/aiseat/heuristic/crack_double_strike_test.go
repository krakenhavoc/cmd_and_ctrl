package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crack_double_strike_test.go is Config.CrackBackDoubleStrike: an
// opposing double striker's next hit counts twice in the crack-back.

func noCrackDouble() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.CrackBackDoubleStrike = false
	return heuristic.NewWithConfig(cfg)
}

// doubleStrikeCrack is TestLoneFlyingBlockerStaysHomeAtLethalCommanderDamage
// with the hit doubled: Aurelia, the Law Above wearing Embercleave (6/6,
// flying, double strike) at `dealt` commander damage, the bot on `life`,
// and Valgavoth its only flying blocker. Moves 1 and 2 send Valgavoth.
func doubleStrikeCrack(t *testing.T, life, dealt int, cmdr bool) aiseat.Input {
	opts := []cardOpt{keywords("flying", "double strike")}
	if cmdr {
		opts = append(opts, commander())
	}
	aurelia := creature(cardID(60), 1, "Aurelia, the Law Above", 6, 6, opts...)
	me := newSeat(0, withLife(life), func(p *protocol.PlayerView) {
		if dealt > 0 {
			p.CommanderDamage = map[string]int{aurelia.InstanceID: dealt}
		}
	})
	v := newView([]protocol.PlayerView{me, newSeat(1, withLife(14)), newSeat(2, withLife(30))},
		withBattlefield(
			creature(cardID(10), 0, "Valgavoth, Harrower of Souls", 9, 9, keywords("flying")),
			creature(cardID(11), 0, "Bear", 2, 2),
			aurelia,
			creature(cardID(61), 1, "Spirit", 1, 1),
			creature(cardID(70), 2, "Wall", 0, 8, keywords("defender")),
		), withTurn(26, 0, "declare_attackers"))
	return input(0, v, passMove(0),
		attackMove(t, 0, cardID(10), 1), attackMove(t, 0, cardID(10), 2),
		attackMove(t, 0, cardID(11), 1), attackMove(t, 0, cardID(11), 2),
	)
}

// At 9 commander damage the 6/6 double striker's next hit is 12 more,
// 21: lethal, though 6 is not. The bot is on 16, so the life it deals is
// not lethal either way. Valgavoth stays home with the switch on, and is
// sent with it off, as before.
func TestDoubleStrikeCommanderKeepsFlyingBlockerHome(t *testing.T) {
	in := doubleStrikeCrack(t, 16, 9, true)
	d := decide(t, heuristic.New(), in)
	if d.Index == 1 || d.Index == 2 {
		t.Fatalf("sent Valgavoth at 9 commander damage from a double-striking Aurelia: %s", d.Reason)
	}
	t.Logf("on: %q %s", in.Moves[d.Index].Label, d.Reason)
	in = doubleStrikeCrack(t, 16, 9, true)
	if d := decide(t, noCrackDouble(), in); d.Index != 1 && d.Index != 2 {
		t.Errorf("with CrackBackDoubleStrike off the bot should send Valgavoth as before: %q %s", in.Moves[d.Index].Label, d.Reason)
	}
}

// The life side: a 6/6 double striker that is no commander, the bot on
// 12. Its next hit is 12, lethal, though 6 is not. Valgavoth stays home
// with the switch on and is sent with it off.
func TestDoubleStrikeAttackerKeepsFlyingBlockerHomeByLife(t *testing.T) {
	in := doubleStrikeCrack(t, 12, 0, false)
	d := decide(t, heuristic.New(), in)
	if d.Index == 1 || d.Index == 2 {
		t.Fatalf("sent Valgavoth at 12 life against a 6/6 double striker: %s", d.Reason)
	}
	t.Logf("on: %q %s", in.Moves[d.Index].Label, d.Reason)
	in = doubleStrikeCrack(t, 12, 0, false)
	if d := decide(t, noCrackDouble(), in); d.Index != 1 && d.Index != 2 {
		t.Errorf("with CrackBackDoubleStrike off the bot should send Valgavoth as before: %q %s", in.Moves[d.Index].Label, d.Reason)
	}
}

// Far from lethal either way (40 life, no commander damage), the switch
// changes nothing.
func TestDoubleStrikeCrackInertFarFromLethal(t *testing.T) {
	on := decide(t, heuristic.New(), doubleStrikeCrack(t, 40, 0, true))
	off := decide(t, noCrackDouble(), doubleStrikeCrack(t, 40, 0, true))
	if on.Index != off.Index {
		t.Errorf("at 40 life the switch changed the attack: on %d (%s), off %d (%s)", on.Index, on.Reason, off.Index, off.Reason)
	}
}
