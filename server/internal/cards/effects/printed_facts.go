package effects

import (
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// printed_facts.go holds the card predicates over a card's PRINTING
// (S82 seam S7-10, game.PrintedFacts): the border, the security stamp,
// the set, the rarity, the artist and the watermark the deck's chosen
// printing shows. A card with no printing (a token, a copy, a test
// fixture that set none) matches none of them.

// SilverBordered matches a card whose printing has a silver border.
func SilverBordered() CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return c.PrintedSilverBordered() }
}

// AcornStamped matches a card whose printing carries the acorn
// security stamp.
func AcornStamped() CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return c.PrintedAcorn() }
}

// FromSet matches a card whose printing is from the set with Scryfall
// code code ("war" for War of the Spark).
func FromSet(code string) CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return c.PrintedInSet(code) }
}

// SecretLairPrinting matches a card whose printing is from a Secret
// Lair product.
func SecretLairPrinting() CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return c.PrintedSecretLair() }
}

// PlaytestPrinting matches a playtest card.
func PlaytestPrinting() CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return c.PrintedPlaytest() }
}

// WithRarity matches a card whose printing has the rarity r ("common",
// "uncommon", "rare", "mythic", ...).
func WithRarity(r string) CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
		return r != "" && strings.EqualFold(c.PrintedRarity(), r)
	}
}

// ByArtist matches a card whose printing credits the artist name
// (exact, case-insensitive).
func ByArtist(name string) CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
		return name != "" && strings.EqualFold(c.PrintedArtist(), name)
	}
}

// WithWatermark matches a card whose printing has the watermark w
// (Scryfall's spelling, case-insensitive).
func WithWatermark(w string) CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
		return w != "" && strings.EqualFold(c.PrintedWatermark(), w)
	}
}

// SecretLairSpell is the cost predicate for "Secret Lair spells": the
// spell's card is a Secret Lair printing (Keeper of the Secret Lair).
func SecretLairSpell() CostPredicate {
	return func(q game.CostQuery) bool { return q.Card.PrintedSecretLair() }
}

// ArtShows matches a card whose printed artwork is known (S82 seam S7-31,
// the checked-in Scryfall Tagger file) to show tag, a Tagger slug in
// cards.ArtTagVocabulary ("there's a tree in its art"). An artwork whose
// tag set is unknown matches neither ArtShows nor ArtLacks.
func ArtShows(tag string) CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
		shows, known := c.PrintedArtShows(tag)
		return known && shows
	}
}

// ArtLacks matches a card whose printed artwork is known not to show tag
// (the "otherwise" of an art question). An unknown artwork does not match.
func ArtLacks(tag string) CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
		shows, known := c.PrintedArtShows(tag)
		return known && !shows
	}
}
