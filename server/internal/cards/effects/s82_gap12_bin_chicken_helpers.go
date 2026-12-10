package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap12_bin_chicken_helpers.go — S82 GAP12 (#6479): the asker-aware
// subtype read behind Bin Chicken's "You may treat Food tokens as though
// they were Junk tokens and vice versa" (game/token_treatment.go). Every
// Food or Junk check a card makes asks through one of these, naming the
// player the check is made for: the controller of the spell, ability or
// static, or the player choosing or paying.

// SubtypeFor is c.HasSubtype(sub) as `asker` reads it: the object's own
// subtypes, or a token the asker treats as one of that subtype.
func SubtypeFor(g *game.Game, asker uuid.UUID, c game.Card, sub string) bool {
	return g.SubtypeForEffect(asker, c, sub)
}

// subtypeWordFor is c.HasSubtypeWord(word) (the clause's word read
// through the judging object's changed words, CR 612.2) as `asker` reads
// it.
func subtypeWordFor(g *game.Game, asker uuid.UUID, c game.Card, word string) bool {
	return c.HasSubtypeWord(word) || g.TokenTreatedAsForEffect(asker, c, word)
}

// FoodFor is "a Food" as `asker` reads it.
func FoodFor(g *game.Game, asker uuid.UUID, c game.Card) bool { return SubtypeFor(g, asker, c, "Food") }

// LeftAsSubtypeFor is LeftAsSubtype as `asker` reads it: the permanent an
// EventLTB names had `subtype` as it last existed, or was a token of a
// subtype the asker treats as one.
func LeftAsSubtypeFor(g *game.Game, asker uuid.UUID, ev game.Event, c game.Card, subtype string) bool {
	if LeftAsSubtype(ev, c, subtype) {
		return true
	}
	return g.TokenTreatedAsLeftForEffect(asker, ev, c, subtype)
}
