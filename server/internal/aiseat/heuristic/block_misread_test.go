package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_misread_test.go pins #7637's three switches: a spent enters
// trigger (block_spent_enters.go), next turn's token burn
// (block_enter_burn.go) and a kill that comes back (block_returns.go).

// withRows is c with its ability rows set.
func withRows(c protocol.CardView, rows ...protocol.AbilityRowView) protocol.CardView {
	c.AbilityRows = rows
	return c
}

func TestASpentEntersTriggerIsNotPricedInABlock(t *testing.T) {
	off := func(c *heuristic.Config) { c.BlockDropsSpentEnters = false }
	// A 2/2 with one triggered row trades with a vanilla 2/2 at 18 life
	// only when the row is spent.
	board := func(row protocol.AbilityRowView) (string, string) {
		t.Helper()
		mine := withRows(creature(cardID(1), 0, "Merchant", 2, 2), row, row)
		atk := creature(cardID(21), 1, "Bear", 2, 2, attacking(0))
		in := blockBoard(t, newSeat(0, withLife(18)), []protocol.CardView{mine}, []protocol.CardView{atk})
		on, _ := blockedOn(t, in, nil)
		was, _ := blockedOn(t, in, off)
		return on, was
	}
	on, was := board(protocol.AbilityRowView{Kind: "triggered", Label: "Drain", Enters: true})
	if on == "" {
		t.Error("the bot kept a 2/2 for the enters trigger it has used")
	}
	if was != "" {
		t.Errorf("switch off: blocked %q; the test no longer shows the difference", was)
	}
	if on, was := board(protocol.AbilityRowView{Kind: "triggered", Label: "Draw a card"}); on != "" || was != "" {
		t.Errorf("a trigger that still works: blocked %q (off %q), want no block", on, was)
	}
}

func TestAChumpCountsNextTurnsTokenBurn(t *testing.T) {
	off := func(c *heuristic.Config) { c.BlockCountsEnterBurn = false }
	// judged-f7b54caf-1659-s1's shape: an indestructible 6/5 attacks, and a
	// free token maker makes n creatures at 3 damage each next turn.
	board := func(life, n int, mana string, more ...protocol.PlayerView) (string, string) {
		t.Helper()
		god := withRows(creature(cardID(21), 1, "Forge God", 6, 5, attacking(0), keywords("indestructible")),
			protocol.AbilityRowView{Kind: "triggered", Label: "3 damage to each opponent",
				Purpose: &protocol.PurposeView{CreatureEnterPayoff: &protocol.CreatureEnterPayoffView{DamageEachOpponent: 3}}})
		maker := creature(cardID(22), 1, "Maker", 1, 1)
		maker.ActivatedAbilities = []protocol.ActivatedAbilityView{{TapCost: true, ManaCost: mana,
			Purpose: &protocol.PurposeView{CreatureTokens: n, CreatureTokenPower: 1, CreatureTokenToughness: 1}}}
		in := blockBoard(t, newSeat(0, withLife(life)), []protocol.CardView{creature(cardID(1), 0, "Wall", 2, 4)}, []protocol.CardView{god})
		in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, maker)
		in.View.Seats = append(in.View.Seats, more...)
		on, _ := blockedOn(t, in, nil)
		was, _ := blockedOn(t, in, off)
		return on, was
	}
	// 20 life is 14 after the hit, and five tokens at 3 each are 15.
	if on, was := board(20, 5, ""); on == "" || was != "" {
		t.Errorf("15 burn at 14: blocked %q (off %q), want the chump only with the switch on", on, was)
	}
	if on, _ := board(20, 2, ""); on != "" {
		t.Errorf("6 burn at 14: blocked %q, want no chump", on)
	}
	if on, _ := board(40, 5, ""); on != "" {
		t.Errorf("40 life: blocked %q, want no chump", on)
	}
	if on, _ := board(20, 5, "{3}"); on != "" {
		t.Errorf("a maker that costs mana: blocked %q, want no chump", on)
	}
	// With another opponent alive the burn alone has to decide it: 15 at 14
	// kills, 15 at 20 does not; 24 kills either way.
	if on, _ := board(20, 5, "", newSeat(2)); on == "" {
		t.Error("three seats, 15 burn: no block, want the chump that survives it")
	}
	if on, _ := board(20, 8, "", newSeat(2)); on != "" {
		t.Errorf("three seats, dead either way: blocked %q, want no chump", on)
	}
}

func TestAKillThatComesBackIsNotACard(t *testing.T) {
	off := func(c *heuristic.Config) { c.BlockKillReturns = false }
	back := protocol.AbilityRowView{Kind: "triggered", Label: "Return it", Purpose: &protocol.PurposeView{ReturnsSource: "battlefield"}}
	board := func(row protocol.AbilityRowView, token bool, mine protocol.CardView) (string, string) {
		t.Helper()
		ghast := withRows(creature(cardID(21), 1, "Ghast", 2, 1, attacking(0)), row)
		ghast.IsToken = token
		in := blockBoard(t, newSeat(0, withLife(30)), []protocol.CardView{mine}, []protocol.CardView{ghast})
		on, _ := blockedOn(t, in, nil)
		was, _ := blockedOn(t, in, off)
		return on, was
	}
	goblin := creature(cardID(1), 0, "Goblin", 1, 1)
	goblin.IsToken = true
	if on, was := board(back, false, goblin); on != "" || was == "" {
		t.Errorf("blocked %q (off %q), want the token kept only with the switch on", on, was)
	}
	// A token does not return, nor does a card whose trigger says nothing.
	if on, _ := board(back, true, goblin); on == "" {
		t.Error("a token copy: no block, want the trade")
	}
	if on, _ := board(protocol.AbilityRowView{Kind: "triggered", Label: "Draw a card"}, false, goblin); on == "" {
		t.Error("an attacker that stays dead: no block, want the trade")
	}
	// A blocker that lives still stops the damage.
	if on, _ := board(back, false, creature(cardID(1), 0, "Giant", 3, 5)); !strings.Contains(on, cardID(21)) {
		t.Errorf("a free block: blocked %q, want it made", on)
	}
}
