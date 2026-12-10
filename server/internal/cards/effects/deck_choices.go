package effects

import (
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// deck_choices.go — S82 seam S9-07 (#6479, owner answer Q7 (a)): card
// abilities that read the choice the owner made for the card while building
// the deck (game.Card.DeckChoices, stamped by the deck importer from the
// row's "{choice: ...}" marker, deck/deck_choices.go).

// ProducedDeckChoiceColors is the ProducedFunc for "{T}: Add one mana of
// either of the circled colors" (Cryptic Spires) and "{T}: Add one mana of
// the chosen color" (Unknown Event Shores): one mana of any colour the deck
// choice names. A card whose deck named none adds nothing, as an uncircled
// card would; the source still taps.
func ProducedDeckChoiceColors() func(*game.Game, uuid.UUID, uuid.UUID) string {
	return func(g *game.Game, _, source uuid.UUID) string {
		var colors []string
		for _, c := range g.DeckChoicesForEffect(source) {
			if slices.Contains(game.AllColors, c) {
				colors = append(colors, c)
			}
		}
		if len(colors) == 0 {
			return ""
		}
		return "{" + strings.Join(colors, "|") + "}"
	}
}

// SpellReleasedInSourcesChosenYear passes on a spell whose printing was
// released in the year the source's deck choice names (The Generational
// Historian, "Spells released in the chosen year"). The release date is the
// printing's (game.Card.Printed, Scryfall's released_at): a copy or a token
// has no printing and was released in no year, and a source with no year
// matches nothing.
func SpellReleasedInSourcesChosenYear() CostPredicate {
	return func(q game.CostQuery) bool {
		year := game.DeckChoiceAt(q.Source, 0)
		return year != "" && q.Card.Printed != nil && strings.HasPrefix(q.Card.Printed.ReleasedAt, year+"-")
	}
}

// SourcesChosenYearInThe1990s passes while the source's chosen year is 1990
// to 1999 (The Generational Historian's "If the chosen year is in the
// 1990s").
func SourcesChosenYearInThe1990s() CostPredicate {
	return func(q game.CostQuery) bool {
		year := game.DeckChoiceAt(q.Source, 0)
		return len(year) == 4 && strings.HasPrefix(year, "199")
	}
}

// StrixhavenCollegeColors are the five Strixhaven colleges' colours (The
// Strixhaven-Lorwyn Rover), as the deck checker reads them
// (deck.StrixhavenColleges); the choice reaches the game normalised, so
// the names match exactly.
var StrixhavenCollegeColors = map[string][2]string{
	"Lorehold":    {"W", "R"},
	"Prismari":    {"U", "R"},
	"Quandrix":    {"U", "G"},
	"Silverquill": {"W", "B"},
	"Witherbloom": {"B", "G"},
}

// RoverSpellMatches is the Rover's spell test against its own deck choice: an
// instant or sorcery that is both the college's colours, or a creature
// spell of the chosen type. With no choice it matches nothing.
func RoverSpellMatches(spell, rover game.Card) bool {
	college, typ := game.DeckChoiceAt(rover, 0), game.DeckChoiceAt(rover, 1)
	if colors, ok := StrixhavenCollegeColors[college]; ok && (spell.IsInstant() || spell.IsSorcery()) &&
		spell.HasColor(colors[0]) && spell.HasColor(colors[1]) {
		return true
	}
	return typ != "" && spell.IsCreature() && spell.HasSubtype(typ)
}
