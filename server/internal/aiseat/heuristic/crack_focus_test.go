package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crack_focus_test.go pins #8135 (Config.CrackBackFocus): the crack-back
// weighs each opponent by the chance it swings at the bot.

// focusBoard is bot103's seed 10300102 turn 17 cut down: me (azorius) at
// `life` with Dragonlord Ojutai, seat 1 with a 3/3 that can't block a
// flier, seat 2 with a big green board (as Goreclaw's attack pump leaves
// it: 26 power), seat 3 with a 4/4 flier. The others are at `others`.
func focusBoard(t *testing.T, life, others int) (protocol.GameView, []legal.Move) {
	t.Helper()
	cards := []protocol.CardView{
		creature(cardID(1), 0, "Dragonlord Ojutai", 5, 4, keywords("flying")),
		creature(cardID(900), 1, "Squirrel", 3, 3),
		creature(cardID(910), 2, "Old Gnawbone", 8, 8),
		creature(cardID(911), 2, "Wurmcoil Engine", 7, 7),
		creature(cardID(912), 2, "Bristling Hydra", 6, 5),
		creature(cardID(913), 2, "Goreclaw, Terror of Qal Sisma", 5, 4),
		creature(cardID(920), 3, "Aurelia, the Law Above", 4, 4, keywords("flying")),
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1, withLife(others)), newSeat(2, withLife(others)), newSeat(3, withLife(others))},
		withBattlefield(cards...), withTurn(17, 0, "declare_attackers"))
	return v, []legal.Move{
		passMove(0),
		attackMove(t, 0, cardID(1), 1),
	}
}

func noFocus(c *heuristic.Config) { c.CrackBackFocus = false }

// At 29, the lowest seat at a table of 40s: no seat kills alone, but seat
// 2 and seat 3 together do, and the lowest seat is the one they swing at.
// Ojutai stays home and blocks the 8/8. Before #8135 it swung for 5, and
// two seats took exactly 29.
func TestLowestSeatKeepsItsBlockerHome(t *testing.T) {
	v, moves := focusBoard(t, 29, 40)
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	off := decideWith(t, in, noFocus)
	if got := chose(t, in, d); !strings.Contains(got, "Pass") {
		t.Fatalf("decided %q (%s); the lowest seat keeps Ojutai home (off: %q %s)", got, d.Reason, chose(t, in, off), off.Reason)
	}
	if got := chose(t, in, off); !strings.Contains(got, "Attack") {
		t.Fatalf("switch off: decided %q (%s); want the old attack", got, off.Reason)
	}
}

// At 40 life no two seats' swings kill: Ojutai swings, as it did.
func TestFocusStillSwingsWhereNoPairKills(t *testing.T) {
	v, moves := focusBoard(t, 40, 40)
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Attack") {
		t.Fatalf("decided %q (%s); at 40 life Ojutai swings", got, d.Reason)
	}
}

func TestCrackBackFocusIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().CrackBackFocus {
		t.Fatal("CrackBackFocus is off in DefaultConfig")
	}
	if heuristic.BaselineConfig().CrackBackFocus {
		t.Fatal("CrackBackFocus is on in BaselineConfig")
	}
}
