package effects

import (
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// guess_outcome.go — the card side of The Fact Checker's "If you would
// guess a card, instead just choose the outcome you want" (S82 S11-15,
// owner answer Q32 (a): it applies to every guess prompt the engine has;
// game/guess_outcome.go).
//
// Every guess in the catalog is asked by its own card's prompt. Each one
// passes what the guess is about to GuessShownFor (a yes-or-no, a number
// or a word prompt) or marks its secret-round ask with
// game.VoteAsk.GuessAbout; when the guesser controls a permanent with
// Spec.ChoosesGuessOutcome, the prompt shows them that answer, and what
// they then answer is the outcome they choose. Nobody else sees it.
//
// A new guess card does the same; the pile-and-guess audit in the
// effects test tree names each guess card and how it reads this.

// ChoosesGuessOutcome reports whether `guesser` chooses the outcome of
// their guesses right now. Caller must hold g.mu.
func ChoosesGuessOutcome(g *game.Game, guesser uuid.UUID) bool {
	return g != nil && g.ChoosesGuessOutcomeForEffect(guesser)
}

// GuessShownFor is what a guess prompt shows `guesser`: the facts the
// guess is about, spelled by game.GuessShownText, when they choose the
// outcome of their guesses; "" otherwise. Each fact is built only when
// it is needed, so a hidden card is read for this guesser alone.
func GuessShownFor(g *game.Game, guesser uuid.UUID, facts func() []string) string {
	if !ChoosesGuessOutcome(g, guesser) {
		return ""
	}
	var parts []string
	if facts != nil {
		parts = facts()
	}
	return game.GuessShownText(parts...)
}

// GuessMVGreaterFact is the fact a "guesses whether its mana value is
// greater than N" guess is about (The Seventh Doctor, Master of
// Predicaments): "its mana value is greater than N" or "is not".
func GuessMVGreaterFact(g *game.Game, card uuid.UUID, n int) string {
	mv := 0
	if c, ok := g.LookupCardForEffect(card); ok {
		mv, _ = g.ManaValueForEffect(c)
	}
	if mv > n {
		return "its mana value is greater than " + strconv.Itoa(n)
	}
	return "its mana value is not greater than " + strconv.Itoa(n)
}
