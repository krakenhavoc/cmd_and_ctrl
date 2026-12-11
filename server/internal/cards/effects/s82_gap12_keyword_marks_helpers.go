package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_gap12_keyword_marks_helpers.go — marking a hand-built row as part of
// a keyword ability (S82 GAP12, game/keyword_abilities.go), for a row whose
// constructor is shared with a card that prints no keyword (Wormfang
// Drake's "sacrifice it unless you exile" is champion's on a Changeling
// Hero) or whose label does not start with the keyword's name.

// KeywordRow marks a triggered row as the keyword `name`'s (a CR 702 name,
// lower case).
func KeywordRow(t game.TriggeredAbility, name string) game.TriggeredAbility {
	t.KeywordRow = name
	return t
}

// KeywordReplacement marks a replacement row as the keyword `name`'s.
func KeywordReplacement(name string, r game.ReplacementEffect) game.ReplacementEffect {
	r.Keyword = name
	return r
}
