package cardsth

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Titania's Song — {3}{G} Enchantment (Antiquities, S82 #5640):
//
//	"Each noncreature artifact loses all abilities and becomes an artifact
//	 creature with power and toughness each equal to its mana value. If
//	 this enchantment leaves the battlefield, this effect continues until
//	 end of turn."
//
// One static ability, three continuous effects (CR 613.1d, 613.1f,
// 613.4b): the creature card type in layer 4, every ability removed in
// layer 6, and base power and toughness equal to the artifact's mana
// value in layer 7b, over every noncreature artifact on the battlefield,
// whoever controls it, read live (CR 611.3a). The set is judged once, as
// the effect starts in layer 4, and the later parts apply to the same
// objects (CR 613.6, StaticAbility.SameSetAs): an artifact that is
// already a creature as the effect begins (a crewed Vehicle, an animated
// artifact) keeps its own size and abilities.
//
// "If this enchantment leaves the battlefield, this effect continues
// until end of turn" is StaticAbility.OutlivesSourceUntilEndOfTurn on
// every row: as the enchantment leaves, the engine keeps the same three
// rows applying until the cleanup step, at the enchantment's timestamp,
// to every noncreature artifact as artifacts come and go (the owner's
// 2026-11-30 decision, option (a); game/static_outlives_source.go).
//
// No simplification.
const titaniasSongTypeRow = "Each noncreature artifact becomes an artifact creature."

func titaniasSongApplies(target *game.Card, _ *game.Game, _ *game.Card) bool {
	return target.IsArtifact() && !target.IsCreature()
}

func init() {
	effects.Register(effects.Spec{
		OracleID:     "30ac0f06-3dd3-4827-8136-4cf8adbf9b12",
		Name:         "Titania's Song",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			{
				Label:                        titaniasSongTypeRow,
				Layer:                        game.Layer4Type,
				AppliesTo:                    titaniasSongApplies,
				OutlivesSourceUntilEndOfTurn: true,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
					if !slices.Contains(c.Types, "Creature") {
						c.Types = append(append([]string(nil), c.Types...), "Creature")
					}
				},
			},
			{
				Label:                        "Each such artifact loses all abilities.",
				Layer:                        game.Layer6Ability,
				RemovesAbilities:             true,
				ContinuesAfterRemoval:        true,
				SameSetAs:                    titaniasSongTypeRow,
				OutlivesSourceUntilEndOfTurn: true,
				Apply:                        func(*game.Characteristic, *game.Card, *game.Game, *game.Card) {},
			},
			{
				Label:                        "Each such artifact has power and toughness each equal to its mana value.",
				Layer:                        game.Layer7PT,
				SubLayer:                     game.SubLayer7B_Set,
				ContinuesAfterRemoval:        true,
				SameSetAs:                    titaniasSongTypeRow,
				OutlivesSourceUntilEndOfTurn: true,
				Apply: func(c *game.Characteristic, target *game.Card, _ *game.Game, _ *game.Card) {
					mv := target.ManaValue()
					c.Power, c.Toughness = mv, mv
				},
			},
		},
	})
}
