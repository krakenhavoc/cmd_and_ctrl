package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ping_body_test.go is #7362's Config.PingsKeepTheBody: a Walking
// Ballista does not spend its counters at a player it cannot kill.

// ballistaAtEight is data37's precon deal 937511 B, turn 10: the bot
// (heuristic0, 7 life) swung a 7/7 Ballista at heuristic2, who went to 8,
// and in the combat damage step it may ping heuristic2 or heuristic1
// (14), or pass. Seven counters do not reach 8.
func ballistaAtEight(t *testing.T, counters int, step string) aiseat.Input {
	t.Helper()
	b := ballista(cardID(1), counters)
	b.Tapped = true
	if step == "combat_damage" {
		b.AttackingTarget = seatID(2).String()
	}
	omo := creature(cardID(20), 3, "Omo, Queen of Vesuva", 1, 5)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(7)), newSeat(1, withLife(14)), newSeat(2, withLife(8)), newSeat(3, withLife(30))},
		withBattlefield(append(swamps(3, 40), b, omo)...), withTurn(10, 0, step))
	v.Turn.PriorityHolder = 0
	at2 := pingMove(t, cardID(1), 1, 2, "Walking Ballista: ping heuristic2")
	at2.Cost = counterCost(cardID(1), "+1/+1", 1)
	at1 := pingMove(t, cardID(1), 1, 1, "Walking Ballista: ping heuristic1")
	at1.Cost = counterCost(cardID(1), "+1/+1", 1)
	return input(0, v, passMove(0), at2, at1)
}

func pingsBlind() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PingsKeepTheBody = false
	return heuristic.NewWithConfig(cfg)
}

// The 7/7 at 8 life, and the last counter of a 1/1 at 9 (937308 B, turn
// 7, postcombat): the bot keeps the creature. With the switch off it
// pings, as develop did.
func TestABallistaKeepsItsCountersShortOfAKill(t *testing.T) {
	for _, tc := range []struct {
		counters int
		step     string
		life     int
	}{{7, "combat_damage", 8}, {6, "combat_damage", 7}, {1, "postcombat_main", 9}} {
		in := ballistaAtEight(t, tc.counters, tc.step)
		in.View.Seats[2].Life = tc.life
		d := decide(t, heuristic.New(), in)
		if d.Index != 0 {
			t.Errorf("%d counters at %d life (%s): chose %q (%s), want a pass", tc.counters, tc.life, tc.step, in.Moves[d.Index].Label, d.Reason)
		}
		if d := decide(t, pingsBlind(), in); d.Index == 0 {
			t.Errorf("%d counters at %d life, switch off: passed (%s), want develop's ping", tc.counters, tc.life, d.Reason)
		}
	}
}

// Controls: seven counters at a seat on 7 are a kill and still go
// (pingFinish), and a ping at a creature is priced as before.
func TestABallistaStillPingsForAKillOrACreature(t *testing.T) {
	in := ballistaAtEight(t, 7, "combat_damage")
	in.View.Seats[2].Life = 7
	d := decide(t, heuristic.New(), in)
	if d.Index != 1 || !strings.Contains(d.Reason, "ping kill") {
		t.Errorf("seven counters at 7 life: chose %q (%s), want the ping kill", in.Moves[d.Index].Label, d.Reason)
	}
	// A 1/1 flier of heuristic1's: one counter kills it.
	in = ballistaAtEight(t, 3, "postcombat_main")
	bird := creature(cardID(21), 1, "Bird", 1, 1, func(c *protocol.CardView) { c.Abilities = []string{"flying"} })
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, bird)
	atBird := activateMove(t, 0, cardID(1), "Walking Ballista: ping Bird", counterCost(cardID(1), "+1/+1", 1))
	atBird.Params = mustJSON(t, map[string]any{"source_card_id": cardID(1), "ability_index": 1,
		"targets": []map[string]string{{"kind": "card", "id": cardID(21)}}})
	in.Moves = append(in.Moves, atBird)
	on, off := rankAll(heuristic.DefaultConfig(), in), rankAll(func() heuristic.Config {
		c := heuristic.DefaultConfig()
		c.PingsKeepTheBody = false
		return c
	}(), in)
	if on[3] != off[3] {
		t.Errorf("the ping at the Bird priced %.2f with the switch, %.2f without", on[3], off[3])
	}
}

var _ = legal.KindPass
