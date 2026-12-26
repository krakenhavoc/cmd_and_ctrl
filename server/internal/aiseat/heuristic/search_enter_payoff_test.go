package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// search_enter_payoff_test.go covers Config.SearchEnterPayoffs (#7317): a
// tutor's pick reads the enter triggers the found card and its tokens fire.

var searchEnterFlat = func(c *heuristic.Config) { c.SearchEnterPayoffs = false }

// goblinSearch is a search among a 3/3 for {2}{R}{R} and a 2/2 for
// {3}{R}{R} that makes three creature tokens, with lands Mountains out.
func goblinSearch(t *testing.T, dest string, lands int, hand []protocol.CardView, board ...protocol.CardView) aiseat.Input {
	t.Helper()
	big := creature(cardID(1), 0, "Big Goblin", 3, 3, withCost("{2}{R}{R}"))
	gang := creature(cardID(2), 0, "Goblin Gang", 2, 2, withCost("{3}{R}{R}"))
	gang.Purpose = &protocol.PurposeView{Tokens: 3, CreatureTokens: 3}
	ch := libraryChoice("matron", "search your library for a Goblin card", 1, 1, big, gang)
	ch.Kind, ch.SearchDest = "search_library", dest
	seats := []protocol.PlayerView{newSeat(0, withLibrary(big, gang), withHand(hand...)), newSeat(1), newSeat(2), newSeat(3)}
	return tutorPick(t, seats, append(mountains(lands, 40), board...), "precombat_main", ch)
}

func TestASearchCountsTheEnterTriggersTheCardAndItsTokensFire(t *testing.T) {
	land := manaLand(cardID(30), 0, "Mountain", "Basic Land — Mountain", "{R}")
	mine, theirs := purphoros(cardID(20), 0), purphoros(cardID(20), 1)
	const gang, big = "take Goblin Gang", "take Big Goblin"
	for _, tc := range []struct {
		name  string
		dest  string
		lands int
		hand  []protocol.CardView
		board []protocol.CardView
		want  string
	}{
		{"five lands cast it", "hand", 5, nil, []protocol.CardView{mine}, gang},
		{"a destination not stated is the hand", "", 5, nil, []protocol.CardView{mine}, gang},
		{"the land in hand is the fifth", "hand", 4, []protocol.CardView{land}, []protocol.CardView{mine}, gang},
		{"one mana short, so nothing fires soon", "hand", 4, nil, []protocol.CardView{mine}, big},
		{"onto the battlefield needs no mana", "battlefield", 0, nil, []protocol.CardView{mine}, gang},
		{"nothing to fire", "hand", 5, nil, nil, big},
		{"an opponent's Purphoros", "hand", 5, nil, []protocol.CardView{theirs}, big},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := goblinSearch(t, tc.dest, tc.lands, tc.hand, tc.board...)
			// #8111's SearchPricesEnters prices Goblin Gang's three tokens
			// themselves; off here, so only the triggers they fire count.
			// #8411's TutorPicksReadSearchDest prices a pick to hand as a
			// card in hand, which counts the tokens too; off, so the pick
			// keeps the search pricing these cases were written against.
			checkPick(t, in, withConfig(func(c *heuristic.Config) { searchPricesEntersOff(c); tutorDestBlind(c) }), tc.want)
			checkPick(t, in, withConfig(func(c *heuristic.Config) { searchEnterFlat(c); searchPricesEntersOff(c); tutorDestBlind(c) }), big)
		})
	}
}
