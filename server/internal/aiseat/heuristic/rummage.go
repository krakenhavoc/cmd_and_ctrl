package heuristic

import (
	"regexp"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// rummage.go is #7074's Config.PriceRummageDraws: a discard prompt that
// pays for draws credits the draws.
//
// valueKeptInHand scores a discard of the bot's own cards by what it
// keeps, so an optional "you may discard two cards. If you do, draw
// three cards" (Thrilling Discovery) always answered nothing: the empty
// answer keeps the most, and the three cards it would draw were never
// in the score. The prompt names the draw ("discard two cards to draw
// three?", "discard up to two cards, then draw that many"), so the
// answer that discards is credited the cards it draws, each at
// Weights.Unknown, the price of a card the bot cannot see yet. The empty
// answer then wins only when the cards it would give up are worth more
// than what it would draw. A loot that discards after it draws names no
// draw after the discard and is left alone, and a mandatory loot's
// fixed count adds the same to every answer.

// rummageReason matches a prompt that discards the chooser's cards and
// then draws: group 1 is the draw count, group 2 " plus one" if any.
// `\bdiscard\b` leaves out "each opponent discards ... you draw".
var rummageReason = regexp.MustCompile(`\bdiscard\b[^—]*?\bdraw (a|an|one|two|three|four|five|six|seven|\d+|that many)( plus one)?(?: cards?)?\b`)

// rummageDrawCount is how many cards an answer naming `named` of the
// prompt's candidates draws, read from the prompt; ok is false for a
// prompt that names no draw after its discard.
func rummageDrawCount(reason string, named int) (int, bool) {
	r := strings.ToLower(reason)
	if i := strings.LastIndex(r, " — "); i >= 0 {
		// The card's name before the dash is not part of the instruction.
		r = r[i:]
	}
	m := rummageReason.FindStringSubmatch(r)
	if m == nil {
		return 0, false
	}
	if m[1] == "that many" {
		n := named
		if m[2] != "" {
			n++
		}
		return n, true
	}
	if named == 0 {
		// "If you do": nothing discarded, nothing drawn.
		return 0, true
	}
	if n, ok := smallNumbers[m[1]]; ok {
		return n, true
	}
	switch m[1] {
	case "six":
		return 6, true
	case "seven":
		return 7, true
	}
	n := 0
	for _, c := range m[1] {
		n = n*10 + int(c-'0')
	}
	return n, true
}

// rummageDrawValue is what the cards a discard answer draws are worth:
// Weights.Unknown each, the cards under the library clock's floor at
// nothing and a draw past the library's last card at suicideValue.
// Zero with the switch off or for a prompt that draws nothing.
func (p *Policy) rummageDrawValue(st *state, ch *protocol.PendingChoiceView, named []string) float64 {
	if !p.cfg.PriceRummageDraws || ch == nil {
		return 0
	}
	picked := 0
	for _, id := range named {
		for i := range ch.Options {
			if ch.Options[i].InstanceID == id {
				picked++
				break
			}
		}
	}
	n, ok := rummageDrawCount(ch.Reason, picked)
	if !ok || n <= 0 {
		return 0
	}
	kept, decks := p.libraryDraws(st, float64(n))
	if decks {
		return suicideValue
	}
	return st.w.Unknown * kept
}
