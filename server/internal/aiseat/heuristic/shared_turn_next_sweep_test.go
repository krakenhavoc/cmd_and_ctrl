package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #9576: the second player of a team has Wrath of God for its team's turn,
// which is next, so its Rabbit stops the 4/4 and not the 1/1
// (TestABlockBeforeMyWrathStopsTheMostDamage at a Two-Headed Giant table).
func TestABlockBeforeTheTeamsTurnReadsMyWrath(t *testing.T) {
	ele := creature(cardID(900), 2, "Elemental", 4, 4, tapped(), attacking(1))
	rab := creature(cardID(901), 2, "Rabbit", 1, 1, tapped(), attacking(1))
	mine := creature(cardID(1), 1, "Rabbit", 1, 1)
	ele.IsToken, rab.IsToken, mine.IsToken = true, true, true
	cards := []protocol.CardView{ele, rab, mine}
	for i := range 4 {
		cards = append(cards, creature(cardID(910+i), 2, "Bear", 4, 4, tapped()))
	}
	cards = append(cards, manaLands(5, 1, 20)...)
	for i := range cards {
		if cards[i].Controller == seatID(1).String() && len(cards[i].ManaAbilities) > 0 {
			cards[i].ManaAbilities = []protocol.ManaAbilityView{{Label: "Add {W}", TapCost: true, Produced: "{W}"}}
		}
	}
	seats := teamSeats(27, 30, func(s []protocol.PlayerView) {
		s[1].Hand.Cards = []protocol.CardView{wrathOfGod(cardID(40), 1)}
	})
	v := newView(seats, withBattlefield(cards...), withTurn(39, 2, "declare_blockers"))
	zero := 0
	v.Turn.NextSeat = &zero
	in := input(1, v,
		blockMove(t, 1, mine.InstanceID, ele.InstanceID),
		blockMove(t, 1, mine.InstanceID, rab.InstanceID),
		finishBlocksMove(1))
	if d := decideWith(t, in, nil); d.Index != 0 {
		t.Errorf("chose move %d (%s); want the Rabbit in front of the Elemental", d.Index, d.Reason)
	}
	if d := decideWith(t, in, func(c *heuristic.Config) { c.SharedTurnNext = false }); d.Index != 1 {
		t.Errorf("switch off: chose move %d (%s); want the old Rabbit trade", d.Index, d.Reason)
	}
}
