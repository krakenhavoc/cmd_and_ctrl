package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// flash_hold_x_tokens_test.go covers Config.HoldXTokenInstants (#10115):
// an instant that makes X creature tokens is held for the end step before
// the bot's turn, as one with a printed count is (flash_hold.go).

// secureTheWastes is "Create X 1/1 white Warrior creature tokens." as the
// catalog declares it: an instant, X tokens of a 1/1 body.
func secureTheWastes(id string) protocol.CardView {
	c := spell(id, 0, "Secure the Wastes", "{X}{W}")
	c.TypeLine = "Instant"
	c.Purpose = &protocol.PurposeView{TokensCounted: "x", CreatureTokenPower: 1, CreatureTokenToughness: 1}
	return c
}

// xTokensTable is seat 0 with Secure the Wastes in hand and eight lands,
// in seat `active`'s `step`, offered the cast at X=5.
func xTokensTable(t *testing.T, active int, step string) aiseat.Input {
	t.Helper()
	c := secureTheWastes(cardID(20))
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, withHand(c), landPlayed(1), withLibraryCount(60)),
			newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4)),
		},
		withBattlefield(lands(8)...),
		withTurn(9, active, step),
	)
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), castXTokensMove(t, c.Name, c.InstanceID, 5))
}

func withoutXTokenHold() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HoldXTokenInstants = false
	return heuristic.NewWithConfig(c)
}

// In its own main phase the bot keeps Secure the Wastes: the Warriors
// would be summoning sick, and made in the end step before its turn they
// attack just as soon. Before the switch it cast them.
func TestXTokenInstantWaitsInTheMainPhase(t *testing.T) {
	in := xTokensTable(t, 0, "precombat_main")
	if got := chose(t, in, decide(t, withoutXTokenHold(), in)); !strings.HasPrefix(got, "Cast Secure the Wastes") {
		t.Fatalf("with the switch off the heuristic chose %q: the test shows nothing", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" {
		t.Fatalf("the heuristic chose %q, want to hold Secure the Wastes", got)
	}
	if !strings.Contains(d.Reason, "hold for an opponent's turn") {
		t.Errorf("reason %q does not name the hold", d.Reason)
	}
}

// Held in an earlier opponent's end step, cast in the one before the
// bot's turn.
func TestXTokenInstantIsCastInTheEndStepBeforeMyTurn(t *testing.T) {
	early := xTokensTable(t, 1, "end")
	if got := chose(t, early, decide(t, heuristic.New(), early)); got != "Pass priority" {
		t.Errorf("in seat 1's end step the heuristic chose %q, want to wait for seat 3's", got)
	}
	last := xTokensTable(t, 3, "end")
	if got := chose(t, last, decide(t, heuristic.New(), last)); !strings.HasPrefix(got, "Cast Secure the Wastes") {
		t.Errorf("in the end step before its turn the heuristic chose %q, want Secure the Wastes", got)
	}
}

func TestHoldXTokenInstantsIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().HoldXTokenInstants {
		t.Error("DefaultConfig: HoldXTokenInstants off")
	}
	if heuristic.BaselineConfig().HoldXTokenInstants {
		t.Error("BaselineConfig: HoldXTokenInstants on")
	}
}
