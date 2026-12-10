package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// chosen_name_type_layers.go — the statics that write the source's chosen
// card name and chosen creature type onto a permanent (Psychic Paper's
// equipped creature, Xantcha, Contains Multitudes herself, S8-35 #6479).

// HasTheChosenNameStatic is "<it> has the chosen name": layer 3, the name the
// source chose (Card.ChosenName) and only that name (CR 612.8). Before an
// answer the permanent keeps its own.
func HasTheChosenNameStatic(label string, appliesTo func(*game.Card, *game.Game, *game.Card) bool) game.StaticAbility {
	return game.StaticAbility{
		Label:     label,
		Layer:     game.Layer3Text,
		AppliesTo: appliesTo,
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
			if source == nil || source.ChosenName == "" {
				return
			}
			// CR 612.8: only the specified name, so no other name
			// it was given in an earlier timestamp either.
			c.Name = source.ChosenName
			c.AllNonlegendaryCreatureNames = false
			c.AllCardNames = false
		},
	}
}

// IsTheChosenCreatureTypeStatic is "<it> is the chosen creature type": layer 4,
// the source's chosen type (Card.NamedTribe) replacing its creature types
// (CR 205.1b). Before an answer the permanent keeps its own.
func IsTheChosenCreatureTypeStatic(label string, appliesTo func(*game.Card, *game.Game, *game.Card) bool) game.StaticAbility {
	return game.StaticAbility{
		Label:     label,
		Layer:     game.Layer4Type,
		AppliesTo: appliesTo,
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
			if source == nil || source.NamedTribe == "" {
				return
			}
			c.SetCreatureTypes([]string{source.NamedTribe})
		},
	}
}
