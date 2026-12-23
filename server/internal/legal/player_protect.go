package legal

import (
	"regexp"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// player_protect.go is #7540: an opponent's item aimed at the seat itself
// that harms it (Lightning Bolt, Incinerate or Arc Trail at the player)
// matches `protect` through #7334's targetOnYouKinds. Only protection,
// hexproof or shroud on the player stops it. A row whose protection
// reaches only permanents (Heroic Intervention's "Permanents you control
// gain hexproof and indestructible", a "target creature you control gains
// hexproof" row) does nothing for it, so where that player target
// is the only thing `protect` matches (protectOnlyYou) such a row does
// not answer now.
//
// No catalog field says whether a protect row covers the player, so the
// row is read from its card's Oracle text, as #7334 reads the item's
// (game.OracleRulesText). A clause whose subject is the player ("You
// gain protection from everything", "You gain hexproof", "you and
// permanents you control gain hexproof", "Players gain hexproof",
// "target player gains shroud") keeps the match. A card with no readable
// text keeps it too: a missed answer costs the player more than an extra
// stop.

// playerProtection is a clause that gives a player protection, hexproof
// or shroud: its subject is "you", a player or players, at the start of
// a sentence or clause (or after "and" or "then"), followed (perhaps through "and …") by gain or
// have. "Permanents you control gain hexproof" has "you" as no subject
// ("you control" sits between it and the verb), so it is no match.
var playerProtection = regexp.MustCompile(`(?i)(?:^|[.;:,•—(\n]\s*|\b(?:then|and)\s+)(?:you|players|each player|all players|target player|that player)(?:\s+and\s+[^.;]*?)?\s+(?:gain|gains|have|has)\s+[^.;]*?\b(?:hexproof|shroud|protection)\b`)

// protectsPlayer reports whether the card's text can give a player
// protection, hexproof or shroud, or whether it can't be read (nil, face
// down, no oracle ID, no card database, unknown card), which keeps the
// match.
func protectsPlayer(c *game.Card) bool {
	if c == nil || c.FaceDown || c.OracleID == "" || game.OracleRulesText == nil {
		return true
	}
	text, ok := game.OracleRulesText(c.OracleID)
	if !ok || text == "" {
		return true
	}
	return playerProtection.MatchString(text)
}

// playerProtectNarrow drops `protect` from matched for a row from card
// where the only match for it is an item aimed at the seat itself
// (protectOnlyYou) and card's text gives no player protection.
func (w *answerWindow) playerProtectNarrow(matched game.Answers, card *game.Card) game.Answers {
	if !w.protectOnlyYou || !matched.Has(game.AnswerProtect) || protectsPlayer(card) {
		return matched
	}
	return matched &^ game.AnswerProtect
}
