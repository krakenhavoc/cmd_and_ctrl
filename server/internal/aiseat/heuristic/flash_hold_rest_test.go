package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// flash_hold_rest_test.go is #7733's Config.FlashHoldCastsTheRest
// (flash_hold_rest.go).

func noFlashHoldRest() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.FlashHoldCastsTheRest = false
	return heuristic.NewWithConfig(c)
}

// flashRestTable is data60's seed 7910100, round 6, cut down: seat 0 on
// 2 life in its first main phase, three untapped Mountains, the land drop
// made, with Cathar Commando (flash, {1}{R}) and a {1}{R} creature with
// no flash in hand. The two can't both be paid for.
func flashRestTable(t *testing.T, other ...protocol.CardView) aiseat.Input {
	t.Helper()
	c := commando(cardID(20))
	hand := append([]protocol.CardView{c}, other...)
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, withHand(hand...), landPlayed(1), withLife(2)),
			newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4)),
		},
		withBattlefield(manaLands(3, 0, 100)...),
		withTurn(9, 0, "precombat_main"),
	)
	v.Turn.PriorityHolder = 0
	moves := []legal.Move{passMove(0), castMove(t, 0, c.InstanceID, "Cast Cathar Commando")}
	for _, o := range other {
		moves = append(moves, castMove(t, 0, o.InstanceID, "Cast "+o.Name))
	}
	return input(0, v, moves...)
}

// The hold's pass would leave the creature with no flash in hand until
// the bot's next turn; it is cast instead, and the Commando keeps.
func TestFlashHoldCastsTheSorcerySpeedCreatureFirst(t *testing.T) {
	in := flashRestTable(t, creature(cardID(21), 0, "Seafloor Oracle", 2, 2))
	d := decide(t, noFlashHoldRest(), in)
	if got := chose(t, in, d); got != "Pass priority" || !strings.HasPrefix(d.Reason, "hold for an opponent's turn") {
		t.Fatalf("with the switch off the heuristic chose %q (%s), want the flash hold's pass: the test shows nothing", got, d.Reason)
	}
	d = decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Cast Seafloor Oracle" {
		t.Fatalf("the heuristic chose %q (%s), want the creature with no flash before the hold", got, d.Reason)
	}
	if !strings.Contains(d.Reason, "cast before the flash hold") {
		t.Errorf("reason %q does not name the rule", d.Reason)
	}
}

// With nothing else to cast, the hold's pass stands.
func TestFlashHoldStillPassesAlone(t *testing.T) {
	in := flashRestTable(t)
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" || !strings.HasPrefix(d.Reason, "hold for an opponent's turn") {
		t.Fatalf("the heuristic chose %q (%s), want the flash hold's pass", got, d.Reason)
	}
}

// A second flash card is no reason to cast now: it keeps as well.
func TestFlashHoldDoesNotCastAnotherFlashCard(t *testing.T) {
	in := flashRestTable(t, creature(cardID(21), 0, "Ambush Viper", 2, 1, keywords("flash")))
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" {
		t.Fatalf("the heuristic chose %q (%s), want the flash hold's pass", got, d.Reason)
	}
}
