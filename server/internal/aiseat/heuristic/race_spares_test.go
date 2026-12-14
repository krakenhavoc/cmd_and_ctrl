package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// race_spares_test.go pins #6597: of the swings that end the game as
// soon, the two-turn race sends the one that hands the defender the
// fewest free kills (Config.RaceSparesFreeKills), not the one with the
// most damage now.

// soldierBoard is a curated-deck window (seed 9100's table, turn 10): a
// seat on 14 behind two 2/2s, a 1/2 and two 1/1s, and my Sphinx (4/6,
// flying), Y'shtola (2/4) and eight 1/1 Soldiers. The Sphinx and
// Y'shtola race on their own, 6 now + 8 next turn. Every Soldier added
// makes NOW one bigger, so #2400's ranking sent all eight, and the 2/2s
// and the 1/2 ate three of them for nothing.
func soldierBoard(t *testing.T) (protocol.GameView, []legal.Move) {
	t.Helper()
	cards := []protocol.CardView{
		creature(cardID(1), 0, "Consecrated Sphinx", 4, 6, keywords("flying")),
		creature(cardID(2), 0, "Y'shtola", 2, 4),
	}
	for i := 0; i < 8; i++ {
		cards = append(cards, creature(cardID(10+i), 0, "Soldier", 1, 1))
	}
	cards = append(cards,
		creature(cardID(900), 1, "Pashalik Mons", 2, 2),
		creature(cardID(901), 1, "Legion Warboss", 2, 2),
		creature(cardID(902), 1, "Goblin", 1, 1),
		creature(cardID(903), 1, "Human", 1, 1),
		creature(cardID(904), 1, "Krenko", 1, 2),
	)
	var mine []string
	for _, c := range cards {
		if c.Controller == seatID(0).String() {
			mine = append(mine, c.InstanceID)
		}
	}
	return newView(
		[]protocol.PlayerView{newSeat(0, withLife(34)), newSeat(1, withLife(14))},
		withBattlefield(cards...),
		withTurn(10, 0, "declare_attackers"),
	), attackAll(t, mine)
}

// raceDeclares plays the bot's attack decisions out on v until it
// passes, and returns the attackers it declared, in order.
func raceDeclares(t *testing.T, v protocol.GameView, moves []legal.Move, tweak func(*heuristic.Config)) []string {
	t.Helper()
	var out []string
	for range 20 {
		in := input(0, v, moves...)
		d := decideWith(t, in, tweak)
		got := chose(t, in, d)
		if strings.Contains(got, "Pass") {
			return out
		}
		if !strings.Contains(d.Reason, raceLabel) {
			t.Fatalf("after %v: decided %q (%s); want the race", out, got, d.Reason)
		}
		id := moves[d.Index].Source.String()
		out = append(out, id)
		v, moves = declared(v, moves, id)
	}
	t.Fatalf("still declaring after %v", out)
	return nil
}

func TestRaceLeavesTheSoldiersTheirBlockersEatHome(t *testing.T) {
	v, moves := soldierBoard(t)
	got := raceDeclares(t, v, moves, nil)
	if want := []string{cardID(1), cardID(2)}; strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("declared %v; want the Sphinx and Y'shtola alone, %v", got, want)
	}
	v, moves = soldierBoard(t)
	if got := raceDeclares(t, v, moves, spendsFree); len(got) != 10 {
		t.Fatalf("knob off: declared %v; want all ten, as #2400's ranking sent them", got)
	}
}

// TestRaceSparesTheBearTheirChiefEats is TestRaceSendsTheSwingThatEndsSoonest's
// board. The commander alone races (3 now + 4 next turn), and so do the
// commander and two Bears (5 now + 2 next turn), but their 3/3 blocks
// one of the Bears and lives. Both kill next turn, so the commander goes
// alone.
func TestRaceSparesTheBearTheirChiefEats(t *testing.T) {
	v, moves := loopBoard(t, false)
	got := raceDeclares(t, v, moves, nil)
	if len(got) != 1 || got[0] != cardID(1) {
		t.Fatalf("declared %v; want the commander alone", got)
	}
}
