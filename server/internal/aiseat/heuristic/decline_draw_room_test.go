package heuristic_test

import (
	"fmt"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// decline_draw_room_test.go is Config.DeclineDrawsReadRoom (#9181): Hakbal's
// "you may put a land card from your hand onto the battlefield. If you don't,
// draw a card", asked in combat.

type declineTable struct {
	held    int // cards in hand, one of them the Island on offer
	max     int // maximum hand size, -1 for none
	drop    bool
	untaps  int  // untapped mana sources; the rest of the eight are tapped
	cheap   bool // the spells in hand cost {1}, not {7}{U}
	noMains bool // the prompt comes after the last main phase
}

func (tb declineTable) answer(t *testing.T, cfg heuristic.Config) string {
	t.Helper()
	const choiceID = "choice-put"
	island := land(cardID(1), 0)
	hand := []protocol.CardView{island}
	for i := 1; i < tb.held; i++ {
		c := creature(cardID(300+i), 0, fmt.Sprintf("Held %d", i), 2, 2)
		c.ManaCost = "{7}{U}"
		if tb.cheap {
			c.ManaCost = "{1}"
		}
		hand = append(hand, c)
	}
	bf := lands(8)
	for i := tb.untaps; i < len(bf); i++ {
		bf[i].Tapped = true
	}
	me := newSeat(0, withHand(hand...))
	me.MaxHandSize = tb.max
	me.LandDropsPerTurn = 1
	if !tb.drop {
		me.LandsPlayedThisTurn = 1
	}
	c := putChoice(choiceID, "battlefield", island)
	c.DeclineDraws = 1
	step, upcoming := "declare_attackers", []string{"declare_blockers", "combat_damage", "end_combat", "postcombat_main", "end", "cleanup"}
	if tb.noMains {
		step, upcoming = "end", []string{"cleanup"}
	}
	v := newView([]protocol.PlayerView{me, newSeat(1)},
		withBattlefield(bf...), withTurn(9, 0, step), withUpcoming(upcoming...), withChoice(c))
	in := input(0, v,
		choiceMove(t, 0, choiceID, "draw", ids()),
		choiceMove(t, 0, choiceID, "put the land", ids(island.InstanceID)))
	return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

func TestADeclinedPutDrawsOnlyIntoRoom(t *testing.T) {
	off := heuristic.DefaultConfig()
	off.DeclineDrawsReadRoom = false
	for _, tc := range []struct {
		name  string
		table declineTable
		want  string
	}{
		{"ten cards, the drop used", declineTable{held: 10, max: 7}, "put the land"},
		{"seven cards and nothing left to play", declineTable{held: 7, max: 7}, "put the land"},
		{"seven cards and a spell still to cast", declineTable{held: 7, max: 7, untaps: 1, cheap: true}, "draw"},
		{"four cards", declineTable{held: 4, max: 7}, "draw"},
		{"ten cards and no maximum hand size", declineTable{held: 10, max: -1}, "draw"},
		{"ten cards and a maximum of twelve", declineTable{held: 10, max: 12}, "draw"},
		{"ten cards after the last main phase", declineTable{held: 10, max: 7, noMains: true}, "put the land"},
	} {
		if got := tc.table.answer(t, heuristic.DefaultConfig()); got != tc.want {
			t.Errorf("%s: the bot chose to %s, want to %s", tc.name, got, tc.want)
		}
		if got := tc.table.answer(t, off); got != "draw" {
			t.Errorf("%s: with the switch off the bot chose to %s, want the draw, as before", tc.name, got)
		}
	}
}

func TestDeclineDrawsReadRoomIsOffInTheBaseline(t *testing.T) {
	if heuristic.BaselineConfig().DeclineDrawsReadRoom || !heuristic.DefaultConfig().DeclineDrawsReadRoom {
		t.Error("want DeclineDrawsReadRoom on in DefaultConfig and off in BaselineConfig")
	}
}
