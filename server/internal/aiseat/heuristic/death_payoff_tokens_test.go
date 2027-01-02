package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// death_payoff_tokens_test.go pins #9480 (death_payoff_tokens.go): a
// death_payoff row declared death_payoff_tokens_only (Nadier's Nightblade)
// is not counted for a nontoken's death.

// strideBoard is seed 26296304 round 10's board for the bot (#9480):
// Teysa Karlov, Woe Strider (a sacrifice outlet) and Nadier's Nightblade,
// no token, with two Serra Angels beside them. tokensOnly says whether the Nightblade's row carries the
// token-only mark, as the catalog now declares it.
func strideBoard(tokensOnly bool) []protocol.CardView {
	teysa := creature(cardID(1), 0, "Teysa Karlov", 2, 4)
	teysa.IsCommander = true
	teysa.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "If a creature dying causes a triggered ability of a permanent you control to trigger, that ability triggers an additional time."}}
	teysa.Purpose = &protocol.PurposeView{DeathExtraTriggers: 1}
	blade := creature(cardID(2), 0, "Nadier's Nightblade", 1, 3)
	blade.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Whenever a token you control leaves the battlefield, each opponent loses 1 life and you gain 1 life.",
		Purpose: &protocol.PurposeView{DeathPayoff: true, DeathPayoffTokensOnly: tokensOnly, TokenDeathLoseLifeEachOpponent: 1}}}
	strider := creature(cardID(3), 0, "Woe Strider", 3, 2)
	strider.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: "Sacrifice another creature: Scry 1.", SacrificeOutlet: true}}
	angel := creature(cardID(4), 0, "Serra Angel", 4, 4, keywords("flying", "vigilance"))
	angel2 := creature(cardID(5), 0, "Serra Angel", 4, 4, keywords("flying", "vigilance"))
	return []protocol.CardView{teysa, blade, strider, angel, angel2}
}

// With no token to drain for, the edict gives up the Nightblade, not Woe
// Strider; with the row unmarked (the wire before #9480) the keep charge
// counted Woe Strider and Teysa as fodder and held the Nightblade.
func TestAnEdictGivesUpATokenOnlyPayoffWithNoToken9480(t *testing.T) {
	if got := payoffEdict(t, "choose_cards", true, strideBoard(true)); got != "Nadier's Nightblade" {
		t.Errorf("gave up %q, want the Nightblade, which no nontoken's death pays", got)
	}
	if got := payoffEdict(t, "choose_cards", true, strideBoard(false)); got != "Woe Strider" {
		t.Errorf("unmarked row: gave up %q, want Woe Strider; the test no longer shows the difference", got)
	}
}
