package legal

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// answer_window_body_spell.go is #8171: #7078's, #7167's and #7193's
// shape, read for the whole catalog at once instead of card by card.
//
// An opponent's untargeted instant or sorcery reaches the seat (a possible
// wipe, edict or steal, CR 115.10) unless its declaration says `value`.
// Those issues declared `value` on the rows they found. 478 rows still
// declare a body (Draws, Tutors, Lands, Tokens, ExtraTurns, a life drain)
// and no answers, so Demonic Tutor, Harmonize, Explore or Exsanguinate
// held every saving row at the table.
//
// The body alone can't decide it: Ill-Timed Explosion declares Draws and
// deals damage to each creature. So a body-only row is read as the
// `value` it declares nothing beyond only when its Oracle text names
// nothing that could touch another player's permanent (bodyOnlyHarmWords).
// A row that declares nothing, a card whose text can't be read, and a
// text with any of those words still reach, as before: a missed answer
// costs the player more than an extra stop.

// bodyOnlyHarmWords are the words, lowercased with reminder text cut,
// that keep an untargeted body-only spell reaching: what removes, moves,
// steals, shrinks, taps or binds a permanent, what counters or copies,
// what casts or chooses another effect during the resolution (Finale of
// Promise), and the mass nouns a sweep names. "counter" also catches a
// +1/+1 counter on the caster's own creatures, and "tap" an untap; both
// stay reaching, which is only an extra stop.
var bodyOnlyHarmWords = []string{
	"destroy", "exile", "sacrific", "damage", "return", "gain control",
	"gains control", "exchange control", "control of", "-1/-1", "get -",
	"gets -", "counter", "tap", "phase", "fight", "becom", "lose all",
	"loses all", "base power", "switch", "on top of", "bottom of",
	"owner's library", "owners' libraries", "owner's hand", "owners' hands",
	"cast", "copy", "copies", "discard", "goad", "can't", "proliferate",
	"poison", "attach", "face down", "face-down", "transform", "manifest",
	"cloak", "each creature", "all creatures", "each permanent",
	"all permanents", "nonland permanent", "each other", "choose", "vote",
}

// bodyOnlySpell reports whether the opponent's untargeted instant or
// sorcery `e`, whose declaration p names a body but no answers, does
// nothing its printed text could aim at another player's permanents.
func bodyOnlySpell(g *game.Game, e stackEntry, p game.Purpose) bool {
	if p.IsZero() || !p.Sweep.IsZero() {
		return false
	}
	text, _, ok := stackEntryText(g, e)
	if !ok || strings.TrimSpace(text) == "" {
		return false
	}
	return !namesHarm(text)
}

// namesHarm reports whether a card's text has one of bodyOnlyHarmWords
// outside its reminder text.
func namesHarm(text string) bool {
	lower := strings.ToLower(reminderTextRE.ReplaceAllString(
		strings.NewReplacer("−", "-", "’", "'").Replace(text), ""))
	return containsAny(lower, bodyOnlyHarmWords...)
}
