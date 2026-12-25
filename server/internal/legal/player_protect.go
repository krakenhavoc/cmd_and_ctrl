package legal

import (
	"regexp"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// player_protect.go is #7540: an opponent's item aimed at the seat itself
// that harms it (Lightning Bolt at the player) matches `protect` through
// #7334's targetOnYouKinds. A row whose protection reaches only permanents
// (Heroic Intervention's "Permanents you control gain hexproof and
// indestructible", a "target creature you control gains hexproof" row)
// does nothing for it, so where that player target is the only thing
// `protect` matches (protectOnlyYou) such a row does not answer now.
//
// No catalog field says whether a protect row covers the player, so the
// row is read from its card's Oracle text, as #7334 reads the item's (the
// owner's decision of 2026-12-23). The whole card is read, not the one
// row, and a card with no readable text keeps the match: a missed answer
// costs the player more than an extra stop.
//
// #7702 reads the same row against unblocked attackers in the seat's
// combat, where only a clause that stops damage counts. #8126 reads it
// against an opponent's item aimed at the seat's own spell or ability on
// the stack, where only a clause that makes spells uncounterable counts
// (uncounters): hexproof, shroud, protection and phasing reach permanents
// and players, never a spell on the stack.

// savesPlayer is a clause that can stop an item aimed at the player:
//
//   - the player gains or has hexproof, shroud or protection: "You gain
//     hexproof", "You and permanents you control gain hexproof", "Players
//     gain hexproof", "instead you and each permanent you control gain
//     protection", "Until that player's next turn, they gain protection".
//     In "Permanents you control gain hexproof" the verb after "you" is
//     "control", so it is no match;
//   - the harm does nothing to them: "your life total can't change", "you
//     can't lose life" (Flare of Fortitude, Courageous Resolve);
//   - damage to them is prevented by a row that declares `protect` without
//     `prevent` (Withstand's "any target");
//   - the item is moved off them (Bolt Bend, Mizzium Meddler);
//   - the hand a discard would take is put away (Ignorant Bliss).
var savesPlayer = regexp.MustCompile(`(?i)\b(?:you|players?|player\b[^.;]*?\bthey)(?:\s+and\s+[^.;]*?)?\s+(?:each\s+)?(?:gains?|have|has)\s+(?:hexproof|shroud|protection)\b` +
	`|\bcan't lose (?:life|the game)\b|\blife total can't change\b` +
	`|\bprevent\b[^.]*?\bdamage\b[^.]*?\b(?:to you|any target|players?)\b` +
	`|\b(?:change (?:the|a|any) targets? of|new targets for) target\b` +
	`|\bexile all cards from your hand\b`)

// playerProtectNarrow drops `protect` from matched for a row of card where
// the only matches for it are an item aimed at the seat itself
// (protectOnlyYou), unblocked attackers (protectUnblocked, #7702) and an
// item aimed at the seat's own stack item (protectOnlyStack, #8126), and
// card's text has no clause that saves the player from the first, stops
// the damage of the second or keeps the spell from being countered.
func (w *answerWindow) playerProtectNarrow(matched game.Answers, card *game.Card) game.Answers {
	if !(w.protectOnlyYou || w.protectUnblocked || w.protectOnlyStack) || !matched.Has(game.AnswerProtect) {
		return matched
	}
	if card == nil || card.FaceDown || card.OracleID == "" || game.OracleRulesText == nil {
		return matched
	}
	text, ok := game.OracleRulesText(card.OracleID)
	if !ok || text == "" ||
		(w.protectOnlyYou && savesPlayer.MatchString(text)) ||
		(w.protectUnblocked && w.stopsUnblockedDamage(text)) ||
		(w.protectOnlyStack && uncounters(text)) {
		return matched
	}
	return matched &^ game.AnswerProtect
}

// stopsUnblockedDamage reports whether a card's text has a clause that
// could stop the combat damage of the unblocked attackers at the seat
// (#7702, the owner's decision of 2026-12-24). It is stricter than
// savesPlayer: combat damage targets nothing, so hexproof and shroud on the
// player do nothing (CR 702.11c, 702.18a), nor does moving a target.
//
//   - At the player: the player gains protection (CR 702.16e), can't lose
//     life or the game, or has a life total that can't change, or the
//     damage is prevented.
//   - At a planeswalker or a battle: a permanent gains protection, or leaves
//     the fight (it phases out, is exiled or is returned).
func (w *answerWindow) stopsUnblockedDamage(text string) bool {
	lower := strings.ToLower(text)
	if w.unblockedAtPlayer {
		for _, m := range savesPlayer.FindAllStringIndex(lower, -1) {
			clause, _, _ := strings.Cut(lower[m[0]:], ".")
			if containsAny(clause, "protection", "can't lose", "life total can't change", "prevent") {
				return true
			}
		}
	}
	if w.unblockedAtPermanent {
		for _, clause := range strings.FieldsFunc(lower, func(r rune) bool { return r == '.' || r == '\n' }) {
			if containsAny(clause, "permanent", "planeswalker", "battle ") &&
				containsAny(clause, "protection from", "phase out", "phases out", "exile target", "exile up to", "return target") {
				return true
			}
		}
	}
	return false
}

// uncounters reports whether a card's text has a clause that keeps the
// seat's spell or ability from being countered (#8126): "Spells you
// control can't be countered this turn" (Veil of Summer, Autumn's Veil),
// "target spell can't be countered". Its own "This spell can't be
// countered" doesn't count.
func uncounters(text string) bool {
	lower := strings.ReplaceAll(strings.ToLower(text), "this spell can't be countered", "")
	return strings.Contains(lower, "can't be countered")
}

// containsAny reports whether s contains one of the substrings.
func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

// reachesPastYou reports whether an item that targets the seat could also
// harm what the seat controls through that target: "each creature that
// player controls" (Flame Wave), where a row that protects only permanents
// does answer. Also when its text can't be read.
func reachesPastYou(g *game.Game, e stackEntry) bool {
	text, _, ok := stackEntryText(g, e)
	return !ok || text == "" || strings.Contains(text, "controls") || strings.Contains(text, "they control")
}

// rowPrinter is the card whose Oracle text prints the row being
// enumerated: its source, or nil for a row another object gave it, whose
// text is on a card this doesn't look for (an unreadable row).
func (e *enumerator) rowPrinter(source *game.Card) *game.Card {
	if e.rowOrigin.Granted() || e.rowOrigin.Borrowed {
		return nil
	}
	return source
}
