package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// commander_track_test.go is #8551's Config.CommanderTrackFocus.

// trackBoard is the bot's flying commander of power pw with every seat
// open: seat 1 with a tapped lead/lead creature, none at 0 (a 5/5 makes it
// the threat leader by far), seat 2 on life with dmg of the commander's
// damage, seat 3 with none.
func trackBoard(t *testing.T, dmg, pw, life, lead int) (protocol.GameView, []legal.Move) {
	t.Helper()
	cmdr := creature(cardID(1), 0, "Aurelia", pw, 4)
	cmdr.IsCommander = true
	cmdr.Abilities = []string{"flying", "vigilance"}
	cards := []protocol.CardView{cmdr}
	if lead > 0 {
		cards = append(cards, creature(cardID(901), 1, "Bristling Hydra", lead, lead, tapped()))
	}
	marked := func(p *protocol.PlayerView) {
		if dmg > 0 {
			p.CommanderDamage = map[string]int{cardID(1): dmg}
		}
		p.Life = life
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2, marked), newSeat(3)},
		withBattlefield(cards...), withTurn(11, 0, "declare_attackers"))
	return v, []legal.Move{
		passMove(0),
		attackMove(t, 0, cardID(1), 1),
		attackMove(t, 0, cardID(1), 2),
		attackMove(t, 0, cardID(1), 3),
	}
}

func TestCommanderKeepsHittingItsTrack(t *testing.T) {
	v, moves := trackBoard(t, 8, 4, 40, 0)
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Seat2") {
		t.Errorf("decided %q (%s); want the commander at Seat2, which has 8 of its damage", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.CommanderTrackFocus = false })
	if got := chose(t, in, off); strings.Contains(got, "Seat2") {
		t.Errorf("switch off: decided %q (%s); want the threat leader or the focus, as before", got, off.Reason)
	}
}

// TestCommanderKeepsTheThreatLeader: with seat 1 far ahead on threat (a
// 5/5 against nothing), the commander's damage at Seat2 does not pull it
// off the leader.
func TestCommanderKeepsTheThreatLeader(t *testing.T) {
	v, moves := trackBoard(t, 8, 4, 40, 5)
	in := input(0, v, moves...)
	on := chose(t, in, decideWith(t, in, nil))
	off := chose(t, in, decideWith(t, in, func(c *heuristic.Config) { c.CommanderTrackFocus = false }))
	if on != off || !strings.Contains(on, "Seat1") {
		t.Errorf("a far threat leader: decided %q with the switch and %q without; want Seat1 both ways", on, off)
	}
}

// TestCommanderWithNoTrackIsUnchanged: with none of its damage anywhere,
// the switch changes nothing.
func TestCommanderWithNoTrackIsUnchanged(t *testing.T) {
	v, moves := trackBoard(t, 0, 4, 40, 0)
	in := input(0, v, moves...)
	on := chose(t, in, decideWith(t, in, nil))
	off := chose(t, in, decideWith(t, in, func(c *heuristic.Config) { c.CommanderTrackFocus = false }))
	if on != off {
		t.Errorf("no commander damage: decided %q with the switch and %q without; want the same", on, off)
	}
}

func TestIssue8551SwitchIsOffInTheBaseline(t *testing.T) {
	if heuristic.BaselineConfig().CommanderTrackFocus || !heuristic.DefaultConfig().CommanderTrackFocus {
		t.Error("CommanderTrackFocus must be on in DefaultConfig and off in BaselineConfig")
	}
}

// TestWeakCommanderKeepsTheTableFocus: a 1-power commander's track saves
// nothing where it needs as many hits as the seat's life (19 of each), and
// is no plan where it is 20 hits from the kill (Sai, Master Thopterist at a
// seat on 38 life). Either way the switch changes nothing.
func TestWeakCommanderKeepsTheTableFocus(t *testing.T) {
	for _, tc := range []struct{ dmg, life int }{{2, 19}, {1, 38}} {
		v, moves := trackBoard(t, tc.dmg, 1, tc.life, 0)
		in := input(0, v, moves...)
		on := chose(t, in, decideWith(t, in, nil))
		off := chose(t, in, decideWith(t, in, func(c *heuristic.Config) { c.CommanderTrackFocus = false }))
		if on != off {
			t.Errorf("a 1-power commander, %d damage at a seat on %d: decided %q with the switch and %q without; want the same", tc.dmg, tc.life, on, off)
		}
	}
}
