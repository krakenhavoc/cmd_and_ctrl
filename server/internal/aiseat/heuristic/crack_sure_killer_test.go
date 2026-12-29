package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crack_sure_killer_test.go pins #9937 (Config.CrackSkipsSureKillers):
// an opponent whose swing kills the bot whatever stays home is left out
// of the crack-back's expected damage.

// sureKillerBoard is the bot297 audit's seed 29700300 round 6 cut down:
// me (Gruul, no flier or reach) on `life` with a 5/5 and a 5/6, seat 1
// with `drakes` 2/2 flying Drakes, seat 2 with a 1/2 and a 1/1 on the
// ground, seat 3 with a 2/2 on the ground. The others are on 36.
func sureKillerBoard(t *testing.T, life, drakes int) (protocol.GameView, []legal.Move) {
	t.Helper()
	cards := []protocol.CardView{
		creature(cardID(1), 0, "Grumgully, the Generous", 5, 5),
		creature(cardID(2), 0, "Voracious Hydra", 5, 6),
		creature(cardID(920), 2, "Cruel Celebrant", 1, 2),
		creature(cardID(921), 2, "Spirit", 1, 1),
		creature(cardID(930), 3, "Talrand, Sky Summoner", 2, 2),
	}
	for i := range drakes {
		cards = append(cards, creature(cardID(900+i), 1, "Drake", 2, 2, keywords("flying")))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1, withLife(36)), newSeat(2, withLife(36)), newSeat(3, withLife(36))},
		withBattlefield(cards...), withTurn(6, 0, "declare_attackers"))
	return v, []legal.Move{
		passMove(0),
		attackMove(t, 0, cardID(1), 2),
	}
}

func noSureKillers(c *heuristic.Config) { c.CrackSkipsSureKillers = false }

// At 11 the six Drakes kill the bot through anything it keeps home. The
// 5/5 is worth only the one ground point it stops at home, so it swings
// at seat 2, whose blockers can't profit. With the switch off the
// Drakes' share of the damage priced that point near 4 life, and it
// stayed home.
func TestSureKillerDamageDoesNotKeepBlockersHome(t *testing.T) {
	v, moves := sureKillerBoard(t, 11, 6)
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	off := decideWith(t, in, noSureKillers)
	if got := chose(t, in, d); !strings.Contains(got, "Attack") {
		t.Fatalf("decided %q (%s); the 5/5 swings (off: %q %s)", got, d.Reason, chose(t, in, off), off.Reason)
	}
	if got := chose(t, in, off); !strings.Contains(got, "Pass") {
		t.Fatalf("switch off: decided %q (%s); want the old pass", got, off.Reason)
	}
}

// With three Drakes no opponent kills alone: nothing is left out, and the
// switch decides as it did off.
func TestNoSureKillerLeavesTheCrackBackAlone(t *testing.T) {
	v, moves := sureKillerBoard(t, 11, 3)
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	off := decideWith(t, in, noSureKillers)
	if chose(t, in, d) != chose(t, in, off) || d.Reason != off.Reason {
		t.Fatalf("on %q (%s), off %q (%s); want the same decision", chose(t, in, d), d.Reason, chose(t, in, off), off.Reason)
	}
}

func TestCrackSkipsSureKillersIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().CrackSkipsSureKillers {
		t.Fatal("CrackSkipsSureKillers is off in DefaultConfig")
	}
	if heuristic.BaselineConfig().CrackSkipsSureKillers {
		t.Fatal("CrackSkipsSureKillers is on in BaselineConfig")
	}
}
