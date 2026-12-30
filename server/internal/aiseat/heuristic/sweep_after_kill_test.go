package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_after_kill_test.go — #6724: a sweep that would kill the bot's
// own attackers waits for the second main phase when the swing kills a
// seat now.

// sweepFirst turns off both rules that hold a sweep for the swing:
// SwingBeforeSweep (#8117) holds this Wrath too, so with SweepAfterKill
// alone off the baseline still waited and TestSwingBeforeTheWrath
// skipped on every run.
func sweepFirst() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.SweepAfterKill = false
	cfg.SwingBeforeSweep = false
	return heuristic.NewWithConfig(cfg)
}

func killWrath(id string) protocol.CardView {
	c := spell(id, 0, "Wrath of God", "{2}{W}{W}")
	c.TypeLine = "Sorcery"
	c.Purpose = &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "destroy"}}
	return c
}

// Lost game A 1018 (sweep-after-kill-5b1f250e-1133-s0) in small: three
// attackers (6 power) into a seat at 5 with no creatures, and a big board at
// another seat that makes Wrath of God the scorer's pick.
func TestSwingBeforeTheWrath(t *testing.T) {
	board := append(mountains(4, 40),
		creature(cardID(20), 0, "Y'shtola, Night's Blessed", 2, 4),
		creature(cardID(21), 0, "Mulldrifter", 2, 2, keywords("flying")),
		creature(cardID(22), 0, "Gray Merchant of Asphodel", 2, 4),
		creature(cardID(60), 2, "Wurmcoil Engine", 6, 6, keywords("deathtouch", "lifelink")),
		creature(cardID(61), 2, "Craterhoof Behemoth", 5, 5),
		creature(cardID(62), 2, "Avenger of Zendikar", 5, 5),
		creature(cardID(63), 2, "Terastodon", 9, 9))
	for i := range board[:4] {
		board[i].Colors = nil
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(killWrath(cardID(1)))), newSeat(1, withLife(5)), newSeat(2, withLife(30))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(1), "Cast Wrath of God")}
	if i, why := decideOn(t, sweepFirst(), v, moves...); i != 1 {
		t.Fatalf("with both switches off chose %q (%s), want the Wrath; the test no longer shows the difference", moves[i].Label, why)
	}
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 0 || !strings.Contains(why, "second main phase") {
		t.Fatalf("chose %q (%s), want the swing first", moves[i].Label, why)
	}

	// With a blocker that holds the swing to 4, there is no kill to wait
	// for: the Wrath is cast.
	v.Battlefield.Cards = append(v.Battlefield.Cards, creature(cardID(64), 1, "Wall of Omens", 0, 4))
	v.Battlefield.Count = len(v.Battlefield.Cards)
	if _, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "second main phase") {
		t.Errorf("the Wall holds the swing below 5; nothing to wait for: %s", why)
	}
}

// A sweep that spares the bot's attackers (here, one that hits only the
// opponents' creatures) leaves the swing's kill as it is: cast now.
func TestOneSidedSweepGoesFirst(t *testing.T) {
	wrath := killWrath(cardID(1))
	wrath.Purpose.Sweep.OpponentsOnly = true
	board := append(mountains(4, 40),
		creature(cardID(20), 0, "Y'shtola, Night's Blessed", 2, 4),
		creature(cardID(21), 0, "Mulldrifter", 2, 2, keywords("flying")),
		creature(cardID(22), 0, "Gray Merchant of Asphodel", 2, 4),
		creature(cardID(60), 2, "Wurmcoil Engine", 6, 6, keywords("deathtouch", "lifelink")))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(wrath)), newSeat(1, withLife(4)), newSeat(2, withLife(30))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(1), "Cast Wrath of God")}
	if _, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "second main phase") {
		t.Errorf("a one-sided sweep kept for later: %s", why)
	}
}
