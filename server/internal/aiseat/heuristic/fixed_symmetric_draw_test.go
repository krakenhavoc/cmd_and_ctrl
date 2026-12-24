package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// fixed_symmetric_draw_test.go is Config.PriceFixedSymmetricDraws
// (#7764, #3615 data62): a printed number each player draws (Temple
// Bell's 1) is priced as Folio of Fancies' X.

const templeBellRow = "Temple Bell: {T}: Each player draws a card"

func fixedDrawsOff() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.PriceFixedSymmetricDraws = false })
}

func templeBell(id string) protocol.CardView {
	return protocol.CardView{
		InstanceID: id, Name: "Temple Bell", TypeLine: "Artifact", ManaCost: "{3}",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true,
		ActivatedAbilities: []protocol.ActivatedAbilityView{{
			Index: 0, Label: "{T}: Each player draws a card", TapCost: true,
			Purpose: &protocol.PurposeView{Answers: &[]string{"value"}, EachPlayerDraws: 1},
		}},
	}
}

func templeBellMove(t *testing.T, id string) legal.Move {
	return activateMove(t, 0, id, templeBellRow, nil)
}

// fixedBellTable is data62's seed 7930800, round 10, cut down: the bot on
// `life` with five cards, three opponents (or `seats`-1), Temple Bell
// untapped, in its own precombat main.
func fixedBellTable(life, seats int, extra ...protocol.CardView) protocol.GameView {
	ps := []protocol.PlayerView{newSeat(0, withLife(life), withHandCount(5))}
	for i := 1; i < seats; i++ {
		ps = append(ps, newSeat(i, withLife(20), withHandCount(4)))
	}
	cards := append(append(lands(4), templeBell(cardID(1))), extra...)
	return newView(ps, withTurn(10, 0, "precombat_main"), withBattlefield(cards...))
}

// At 3 life with three opponents a card for each of them is not worth
// the bot's one: it passes. Off, it taps the Bell at the flat +0.50.
func TestTempleBellDoesNotFeedThreeOpponents(t *testing.T) {
	in := input(0, fixedBellTable(3, 4), passMove(0), templeBellMove(t, cardID(1)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to pass", got)
	}
	if got := chose(t, in, decide(t, fixedDrawsOff(), in)); got != templeBellRow {
		t.Errorf("with PriceFixedSymmetricDraws off it chose %q; the test shows nothing", got)
	}
}

// In a duel the card it gives is one for one: the Bell is no better than
// passing either (seed 7930705 tapped it on five turns running at +0.50).
func TestTempleBellInADuelIsNoGain(t *testing.T) {
	in := input(0, fixedBellTable(39, 2), passMove(0), templeBellMove(t, cardID(1)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q in a duel, want to pass", got)
	}
}

// With the bot's own draw punisher out, each opponent's card costs it
// life: into a seat on 1 the Bell kills, and it is tapped.
func TestTempleBellWithAPunisherIsTapped(t *testing.T) {
	v := fixedBellTable(30, 2, crawler(cardID(2), 0))
	v.Seats[1].Life = 1
	in := input(0, v, passMove(0), templeBellMove(t, cardID(1)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != templeBellRow {
		t.Errorf("the heuristic chose %q, want the Bell that kills the seat on 1", got)
	}
}
