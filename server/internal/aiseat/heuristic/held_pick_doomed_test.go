package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// held_pick_doomed_test.go is #10380 (judged161, seed 16120003, round
// 13): under a lethal attack the removal stays on an attacker only while
// removing it could keep the bot alive. Terminate went at an attacking
// 5/6 Plant (+5.92) over a held Avenger of Zendikar (+151.94) on 5 life,
// and 14 trampling power still killed the seat.

// lethalPlantsTable is attackerTable on 1 life with a second 1/1 Plant attacking
// the bot beside the first, and the bot's own creatures in mine.
func lethalPlantsTable(t *testing.T, mine ...protocol.CardView) aiseat.Input {
	t.Helper()
	in := attackerTable(t, creature(cardID(3), 1, "Plant", 1, 1))
	second := creature(cardID(4), 1, "Plant", 1, 1)
	second.AttackingTarget = seatID(0).String()
	second.AttackingTargetKind = "player"
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, second)
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, mine...)
	in.View.Battlefield.Count = len(in.View.Battlefield.Cards)
	in.View.Seats[0].Life = 1
	return in
}

// With no blocker the other Plant kills the bot whichever is removed, so
// the card goes at its best pick.
func TestRemovalAtALethalAttackerItCantStopGoesAtTheBestPick(t *testing.T) {
	in := lethalPlantsTable(t)
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Mortify the Dragon" || !strings.Contains(d.Reason, "best pick") {
		t.Errorf("on 1 life facing two 1/1s and no blocker: chose %q (%q), want the Dragon at the card's best pick", got, d.Reason)
	}
}

// With a blocker for the other Plant, removing this one keeps the bot
// alive, so the card is not moved to the Dragon: the answer stays with
// the attack (here the bot waits to block first, as develop does).
func TestRemovalAtALethalAttackerItStopsWithABlockIsKept(t *testing.T) {
	in := lethalPlantsTable(t, creature(cardID(5), 0, "Bear", 2, 2))
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got == "Mortify the Dragon" || strings.Contains(d.Reason, "Dragon") {
		t.Errorf("on 1 life facing two 1/1s with a 2/2 at home: chose %q (%q), want the card kept for the Plants", got, d.Reason)
	}
}
