package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// flash_hold_test.go is #6680's Config.HoldFlashCreatures (flash_hold.go).

func noFlashHold() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HoldFlashCreatures = false
	return heuristic.NewWithConfig(c)
}

// commando is Cathar Commando: a 3/1 with flash for {1}{R} here, so the
// test's Mountains pay for it.
func commando(id string, opts ...cardOpt) protocol.CardView {
	return creature(id, 0, "Cathar Commando", 3, 1, append([]cardOpt{keywords("flash")}, opts...)...)
}

// flashTable is seat 0 with Cathar Commando in hand and `lands` untapped
// Mountains, in seat `active`'s `step`, with the land drop made. extra
// cards join the battlefield.
func flashTable(t *testing.T, c protocol.CardView, active int, step string, extra ...protocol.CardView) aiseat.Input {
	t.Helper()
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, withHand(c), landPlayed(1)),
			newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4)),
		},
		withBattlefield(append(manaLands(3, 0, 100), extra...)...),
		withTurn(9, active, step),
	)
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), castMove(t, 0, c.InstanceID, "Cast Cathar Commando"))
}

// In its own main phase, with nothing else to cast, the bot keeps the
// flash creature: cast now it is summoning sick, cast in the end step
// before its turn it attacks just as soon.
func TestFlashCreatureWaitsInTheMainPhase(t *testing.T) {
	in := flashTable(t, commando(cardID(20)), 0, "precombat_main")
	if got := chose(t, in, decide(t, noFlashHold(), in)); got != "Cast Cathar Commando" {
		t.Fatalf("without the hold the heuristic chose %q: the test shows nothing", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" {
		t.Fatalf("the heuristic chose %q, want to hold the flash creature", got)
	}
	if !strings.Contains(d.Reason, "hold for an opponent's turn") {
		t.Errorf("reason %q does not name the hold", d.Reason)
	}
}

// In an opponent's turn it is held, except in the end step before the
// bot's turn, where it is cast.
func TestFlashCreatureIsCastInTheEndStepBeforeMyTurn(t *testing.T) {
	early := flashTable(t, commando(cardID(20)), 1, "end")
	if got := chose(t, early, decide(t, heuristic.New(), early)); got != "Pass priority" {
		t.Errorf("in seat 1's end step the heuristic chose %q, want to wait for seat 3's", got)
	}
	if got := chose(t, early, decide(t, noFlashHold(), early)); got != "Cast Cathar Commando" {
		t.Errorf("without the hold the heuristic chose %q in seat 1's end step", got)
	}
	last := flashTable(t, commando(cardID(20)), 3, "end")
	if got := chose(t, last, decide(t, heuristic.New(), last)); got != "Cast Cathar Commando" {
		t.Errorf("in the end step before its turn the heuristic chose %q, want the flash creature", got)
	}
}

// When an opponent attacks the bot, the flash creature comes in to block.
// #8420: for a trade its block takes, a 5/1; Commando for a 2/2 is one
// the block refuses at 40 (flash_block_release_test.go).
func TestFlashCreatureAmbushesAnAttacker(t *testing.T) {
	brute := creature(cardID(30), 1, "Brute", 5, 1, attacking(0))
	in := flashTable(t, commando(cardID(20)), 1, "declare_attackers", brute)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Cathar Commando" {
		t.Errorf("attacked, the heuristic chose %q, want to flash in the blocker", got)
	}
	// An attack at another seat is no reason.
	other := creature(cardID(30), 1, "Bear", 2, 2, attacking(2))
	in = flashTable(t, commando(cardID(20)), 1, "declare_attackers", other)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("with seat 2 attacked, the heuristic chose %q, want to keep holding", got)
	}
}

// A flash creature with haste attacks this turn if cast now: it is not
// held before the bot's attack.
func TestHastyFlashCreatureIsNotHeld(t *testing.T) {
	in := flashTable(t, commando(cardID(20), keywords("haste")), 0, "precombat_main")
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Cathar Commando" {
		t.Errorf("the heuristic chose %q, want the hasty creature now", got)
	}
}
