package deck

import (
	"fmt"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
)

// conspiracy_deck.go — conspiracies whose text changes what the deck may hold
// (S82 seam, #5458; ADR 0227's 2026-11-30 amendment).
//
// A conspiracy reaches the game from the deck's sideboard (ADR 0227 §2), so
// the checker finds it there. The owner's decision: a deck-construction clause
// of a conspiracy is checked against the deck the player submitted, as every
// deck rule is. Two clauses are printed:
//
//   - Advantageous Proclamation: "Your minimum deck size is reduced by five."
//     Each copy lowers the minimum by five: CR 100.2a's 60 in constructed, and
//     CR 903.5a's 100 in Commander, whose maximum stays 100 ("the minimum deck
//     size and the maximum deck size are both 100").
//   - Sovereign's Realm: "Your starting deck can't have basic land cards."
//
// Read off the oracle text, as a Rulebreaker commander's clauses are
// (rulebreaker.go), so a clause this file does not recognise changes nothing.

const (
	conspiracyMinDeckSize = "Your minimum deck size is reduced by five"
	conspiracyNoBasics    = "Your starting deck can't have basic land cards"
	// conspiracyMinDeckStep is the "five" of Advantageous Proclamation.
	conspiracyMinDeckStep = 5
	// CodeBasicLandNotAllowed flags a basic land card in a deck whose
	// conspiracy says the starting deck can't have one (Sovereign's
	// Realm).
	CodeBasicLandNotAllowed = "basic_land_not_allowed"
)

// conspiracyDeckRules is what the deck's conspiracies change.
type conspiracyDeckRules struct {
	// minReduction is how far the minimum deck size is lowered.
	minReduction int
	// noBasicsFrom names the conspiracy that bars basic land cards, or "".
	noBasicsFrom string
}

func isConspiracyCard(c cards.Card) bool {
	f := strings.Fields(c.TypeLine)
	return len(f) > 0 && f[0] == "Conspiracy"
}

// conspiracyRules reads the deck-construction clauses of the conspiracies in
// the list's sideboard.
func conspiracyRules(list *List) conspiracyDeckRules {
	var r conspiracyDeckRules
	for _, c := range list.Sideboard {
		if !isConspiracyCard(c) {
			continue
		}
		if strings.Contains(c.OracleText, conspiracyMinDeckSize) {
			r.minReduction += conspiracyMinDeckStep
		}
		if strings.Contains(c.OracleText, conspiracyNoBasics) && r.noBasicsFrom == "" {
			r.noBasicsFrom = c.Name
		}
	}
	return r
}

// noBasicsViolations is one violation per distinct basic land card the deck
// holds when a conspiracy bars them.
func (r conspiracyDeckRules) noBasicsViolations(list *List) []Violation {
	if r.noBasicsFrom == "" {
		return nil
	}
	var vs []Violation
	seen := map[string]bool{}
	for _, c := range list.Mainboard {
		if !isBasicLand(c) || seen[c.Name] {
			continue
		}
		seen[c.Name] = true
		vs = append(vs, Violation{
			Code:    CodeBasicLandNotAllowed,
			Card:    c.Name,
			Message: fmt.Sprintf("%q is a basic land card; with %s your starting deck can't have basic land cards", c.Name, r.noBasicsFrom),
		})
	}
	return vs
}
