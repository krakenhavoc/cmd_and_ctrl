package cardse

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Erase (Not the Urza's Legacy One) — Instant {2}{W} (Unhinged, S82 f161,
// #6479):
//
//	"If you control two or more white permanents that share an artist, you
//	 may cast this spell without paying its mana cost.
//	 Exile target enchantment."
//
// The free cast is an alternative cost with a condition read when the cast is
// priced: the caster controls two or more white permanents whose printings
// credit one artist (game.PrintedFacts, S7-10). The condition is not a
// requirement: the spell can always be cast for {2}{W}.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bd8bc323-5f9f-4251-845a-b6284661ec50",
		Name:         "Erase (Not the Urza's Legacy One)",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPermanent("target enchantment", effects.Enchantment()),
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		AlternativeCosts: []game.AlternativeCost{{
			Key:   "free",
			Label: "Cast without paying its mana cost (you control two or more white permanents that share an artist)",
			Condition: func(g *game.Game, controller uuid.UUID) bool {
				return effects.ControlsPermanentsSharingAnArtist(g, controller, 2, func(c *game.Card) bool { return c.HasColor("W") })
			},
		}},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.ExileFirstLegalCardTarget(ctx.Game, item)
		},
	})
}
