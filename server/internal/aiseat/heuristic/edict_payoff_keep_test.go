package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// edict_payoff_keep_test.go pins Config.EdictKeepsDeathPayoff (#9296,
// edict_payoff_keep.go): an edict's pick keeps a death payoff beside the
// tokens it drains for.

// nightbladeBoard is the shape of seed 2600301's round 5 board for seat 0
// (#9296): Teysa Karlov, Nadier's Nightblade, Vindictive Vampire,
// Skullclamp and two 1/1 flying Spirit tokens. With outlet, a Viscera Seer
// too. The logged window is judged-f30843b4-1816-s1
// (edict_payoff_keep_internal_test.go).
func nightbladeBoard(outlet bool) []protocol.CardView {
	each := 1
	teysa := creature(cardID(1), 0, "Teysa Karlov", 2, 4)
	teysa.IsCommander = true
	teysa.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "If a creature dying causes a triggered ability of a permanent you control to trigger, that ability triggers an additional time."}}
	teysa.Purpose = &protocol.PurposeView{DeathExtraTriggers: 1}
	blade := creature(cardID(2), 0, "Nadier's Nightblade", 1, 3)
	blade.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Whenever a token you control leaves the battlefield, each opponent loses 1 life and you gain 1 life.",
		Purpose: &protocol.PurposeView{DeathPayoff: true, LoseLifeEachOpponent: each, LifeGain: 1}}}
	vamp := creature(cardID(3), 0, "Vindictive Vampire", 2, 3)
	vamp.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Whenever another creature you control dies, Vindictive Vampire deals 1 damage to each opponent and you gain 1 life.",
		Purpose: &protocol.PurposeView{DeathPayoff: true, DeathPayoffAnyCreature: true, LoseLifeEachOpponent: each, LifeGain: 1}}}
	clamp := creature(cardID(4), 0, "Skullclamp", 0, 0)
	clamp.TypeLine = "Artifact — Equipment"
	board := []protocol.CardView{teysa, blade, vamp, clamp}
	for i := range 2 {
		s := creature(cardID(5+i), 0, "Spirit", 1, 1, keywords("flying"))
		s.IsToken = true
		board = append(board, s)
	}
	if outlet {
		seer := creature(cardID(8), 0, "Viscera Seer", 1, 1)
		seer.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: "Sacrifice a creature: Scry 1.", SacrificeOutlet: true}}
		board = append(board, seer)
	}
	return board
}

// payoffEdict answers a one-creature edict over the creatures of board.
func payoffEdict(t *testing.T, kind string, on bool, board []protocol.CardView) string {
	t.Helper()
	const id = "c-9296"
	ch := protocol.PendingChoiceView{ID: id, Kind: kind, Chooser: seatID(0).String(), Reason: "Merciless Executioner — sacrifice a creature"}
	if kind == "choose_cards" {
		ch.ChooseDestination = "sacrifice"
	}
	in := input(0, newView([]protocol.PlayerView{newSeat(0, withLife(31)), newSeat(1), newSeat(2), newSeat(3)},
		withTurn(17, 1, "precombat_main"), withBattlefield(board...), withChoice(ch)))
	for _, c := range board {
		if c.Name == "Skullclamp" {
			continue
		}
		in.Moves = append(in.Moves, choiceMove(t, 0, id, c.Name, map[string]any{"card_ids": []string{c.InstanceID}}))
	}
	cfg := heuristic.DefaultConfig()
	cfg.EdictKeepsDeathPayoff = on
	return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

// With no token to drain for and no outlet, the payoff is its body.
func TestAnEdictPricesAPayoffWithNothingToFeedItAtItsBody9296(t *testing.T) {
	var board []protocol.CardView
	for _, c := range nightbladeBoard(false) {
		if c.Name != "Spirit" && c.Name != "Teysa Karlov" {
			board = append(board, c)
		}
	}
	board = append(board, creature(cardID(9), 0, "Serra Angel", 4, 4, keywords("flying", "vigilance")))
	if got := payoffEdict(t, "choose_cards", true, board); got != "Nadier's Nightblade" {
		t.Errorf("gave up %q, want the Nightblade, which has no token to drain for", got)
	}
}

// The issue's own board (seed 2600301, round 5): under Teysa Karlov the
// edict gives up a Spirit token, not the Nightblade that drains for it. A
// regression pin: develop `333636bd1` already keeps it with the switch
// off, so the window that needs the switch is the logged one in
// edict_payoff_keep_internal_test.go.
func TestAnEdictKeepsNightbladeBesideItsSpirits9296(t *testing.T) {
	if got := payoffEdict(t, "choose_cards", true, nightbladeBoard(false)); got != "Spirit" {
		t.Errorf("gave up %q, want a Spirit token", got)
	}
}
