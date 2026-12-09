package game

import (
	"strings"

	"github.com/google/uuid"
)

// guess_outcome.go — S82 S11-15 (#6479, owner answer Q32 (a)): The Fact
// Checker's
//
//	"If you would guess a card, instead just choose the outcome you want."
//
// The owner ruled that the replacement applies to every guess prompt the
// engine has. Each guess in the catalog is asked by its card's own
// prompt (a yes-or-no, a number, a letter, one of a secret round's
// options, a card's facts), so the replacement is read by each of them:
// when the guesser controls a permanent with this ability, the prompt
// shows them what the guess is about (the chosen number, whether the
// card is there, the card's facts) and their answer is then the outcome
// they choose rather than a guess. Every outcome a guess can have stays
// open to them (a right guess, or a wrong one of their choosing), which
// is what "choose the outcome you want" leaves them.
//
// A secret round puts the guesser's ask after the secret it is about
// (VoteAsk.ShowsAnswerOf), so the round itself can show it.

// CatalogChoosesGuessOutcome reports whether a battlefield permanent with
// this catalog key turns its controller's guesses into a choice of
// outcome. Populated from effects.Spec.ChoosesGuessOutcome. A nil hook
// finds none.
var CatalogChoosesGuessOutcome func(key string) bool

// ChoosesGuessOutcomeForEffect reports whether `guesser`, a player still
// in the game, controls a permanent that has the ability right now. A
// permanent that has lost its abilities does not count (CR 613.1f,
// through CatalogAbilityKey).
//
// Caller must hold g.mu.
func (g *Game) ChoosesGuessOutcomeForEffect(guesser uuid.UUID) bool {
	if CatalogChoosesGuessOutcome == nil || g.Battlefield == nil || guesser == uuid.Nil || !g.playerInGameLocked(guesser) {
		return false
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != guesser {
			continue
		}
		if key := catalogAbilityKeyOf(c); key != "" && CatalogChoosesGuessOutcome(key) {
			return true
		}
	}
	return false
}

// GuessShownText spells what a guess prompt shows a chooser who chooses
// the outcome: "You choose the outcome you want: <facts>." Each part is
// one fact the guess is about.
func GuessShownText(parts ...string) string {
	var kept []string
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			kept = append(kept, p)
		}
	}
	if len(kept) == 0 {
		return "You choose the outcome you want."
	}
	return "You choose the outcome you want: " + strings.Join(kept, "; ") + "."
}
