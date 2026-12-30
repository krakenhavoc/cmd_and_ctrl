package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crack_seat_spread_test.go pins #10306 (Config.CrackBackSeatSpread): the
// crack-back read seat by seat, a blocker meeting the next seat only if it
// survives its block.

func dragon() cardOpt { return withTypeLine("Creature — Elder Dragon") }

func proDragons() cardOpt {
	return protection(protocol.ProtectionView{Printed: "Dragons", Kind: "subtype", Value: "Dragon"})
}

// seatSpreadBoard is look43's seed 4343000203 round 7, seat 0, cut down: me
// (mono-white-weenie) at `life` with Baneslayer Angel (5/5 flying, first
// strike, lifelink, protection from Dragons) and a 2/1 flier; seat 1 with
// three flying Dragons (11/11, 7/7, 5/5); seat 2 with three non-Dragon
// fliers (4/4, 4/4, 2/1); seat 3 empty, the undefended seat she swings
// at. The others are at 30.
func seatSpreadBoard(t *testing.T, life int, chump cardOpt) (protocol.GameView, []legal.Move) {
	t.Helper()
	cards := []protocol.CardView{
		creature(cardID(1), 0, "Baneslayer Angel", 5, 5, keywords("flying", "first strike", "lifelink"), proDragons()),
		creature(cardID(2), 0, "Selfless Spirit", 2, 1, keywords("flying"), chump),
		creature(cardID(900), 1, "The Ur-Dragon", 11, 11, keywords("flying"), dragon()),
		creature(cardID(901), 1, "Teval, Arbiter of Virtue", 7, 7, keywords("flying"), dragon()),
		creature(cardID(902), 1, "Silverquill, the Disputant", 5, 5, keywords("flying"), dragon()),
		creature(cardID(910), 2, "Aurelia, the Law Above", 4, 4, keywords("flying")),
		creature(cardID(911), 2, "Serra Angel", 4, 4, keywords("flying")),
		creature(cardID(912), 2, "Angel of Invention", 2, 1, keywords("flying")),
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1, withLife(30)), newSeat(2, withLife(30)), newSeat(3, withLife(30))},
		withBattlefield(cards...), withTurn(7, 0, "declare_attackers"))
	return v, []legal.Move{
		passMove(0),
		attackMove(t, 0, cardID(1), 3),
	}
}

func noSpread(c *heuristic.Config) { c.CrackBackSeatSpread = false }

func noOpt() cardOpt { return func(*protocol.CardView) {} }

// The window: pooled, Baneslayer at home saves 2.33 points against
// everyone's 33 flying power, less than the 5 her hit gains, and she
// swings. Read seat by seat she blocks the biggest Dragon on seat 1's turn
// and survives it (protection), then blocks again on seat 2's: away, the
// two seats' swings take 22 or more of her 20. She stays home.
func TestBaneslayerStaysHomeAgainstTwoSeatsOfFliers(t *testing.T) {
	v, moves := seatSpreadBoard(t, 15, noOpt())
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	off := decideWith(t, in, noSpread)
	if got := chose(t, in, d); !strings.Contains(got, "Pass") {
		t.Fatalf("decided %q (%s); Baneslayer blocks on each seat's turn and stays home (off: %q %s)", got, d.Reason, chose(t, in, off), off.Reason)
	}
	if got := chose(t, in, off); !strings.Contains(got, "Attack") {
		t.Fatalf("switch off: decided %q (%s); want the pooled read's attack", got, off.Reason)
	}
}

// At 40 life the two seats' swings leave her alive either way: she swings.
func TestSeatSpreadStillSwingsAtHighLife(t *testing.T) {
	v, moves := seatSpreadBoard(t, 40, noOpt())
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Attack") {
		t.Fatalf("decided %q (%s); at 40 life Baneslayer swings", got, d.Reason)
	}
}

func TestCrackBackSeatSpreadIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().CrackBackSeatSpread {
		t.Fatal("CrackBackSeatSpread is off in DefaultConfig")
	}
	if heuristic.BaselineConfig().CrackBackSeatSpread {
		t.Fatal("CrackBackSeatSpread is on in BaselineConfig")
	}
}
