package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestAKillItsControllersBroodmothReturnsIsNotACard is #8176 cut down
// (seed 10900009): the bot traded blockers for attackers that their
// controller's Luminous Broodmoth returned with flying. With
// Config.BlockKillReturnsDying the kill of a nontoken attacker without
// flying under such a permanent is worth nothing, as a Bloodghast's is
// (#7637), so a token isn't traded for it. A token attacker, an attacker
// with flying, and a Broodmoth under another seat still leave the trade.
func TestAKillItsControllersBroodmothReturnsIsNotACard(t *testing.T) {
	off := func(c *heuristic.Config) { c.BlockKillReturnsDying = false }
	moth := func(seat int) protocol.CardView {
		return withRows(creature(cardID(30), seat, "Broodmoth", 3, 4, keywords("flying")),
			protocol.AbilityRowView{Kind: "triggered", Label: "Return it to the battlefield with a flying counter",
				Purpose: &protocol.PurposeView{ReturnsDying: "nonflying"}})
	}
	board := func(atk protocol.CardView, mine protocol.CardView, mothSeat int) (string, string) {
		t.Helper()
		in := blockBoard(t, newSeat(0, withLife(30)), []protocol.CardView{mine}, []protocol.CardView{atk})
		in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, moth(mothSeat))
		on, _ := blockedOn(t, in, nil)
		was, _ := blockedOn(t, in, off)
		return on, was
	}
	goblin := func(opts ...cardOpt) protocol.CardView {
		g := creature(cardID(1), 0, "Goblin", 1, 1, opts...)
		g.IsToken = true
		return g
	}
	bear := creature(cardID(21), 1, "Bear", 2, 1, attacking(0))
	if on, was := board(bear, goblin(), 1); on != "" || was == "" {
		t.Errorf("blocked %q (off %q), want the token kept only with the switch on", on, was)
	}
	// A token attacker is gone for good; so is one with flying, which the
	// Broodmoth doesn't return.
	tok := bear
	tok.IsToken = true
	if on, _ := board(tok, goblin(), 1); on == "" {
		t.Error("a token attacker: no block, want the trade")
	}
	bird := creature(cardID(21), 1, "Bird", 2, 1, attacking(0), keywords("flying"))
	if on, _ := board(bird, goblin(keywords("reach")), 1); on == "" {
		t.Error("an attacker with flying: no block, want the trade")
	}
	// The Broodmoth returns only its own controller's creatures.
	if on, _ := board(bear, goblin(), 0); on == "" {
		t.Error("the bot's own Broodmoth: no block, want the trade")
	}
	// A blocker that lives still stops the damage.
	if on, _ := board(bear, creature(cardID(1), 0, "Giant", 3, 5), 1); !strings.Contains(on, cardID(21)) {
		t.Errorf("a free block: blocked %q, want it made", on)
	}
}
