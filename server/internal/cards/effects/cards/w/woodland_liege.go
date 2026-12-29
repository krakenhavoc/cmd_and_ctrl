package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Woodland Liege — Creature — Elf Druid Noble {2}{G}, 2/2 (Foundations
// Jumpstart, #5464):
//
//	"Whenever a Beast you control enters, draw a card."
//
// Aether Charge's trigger condition with a draw for its payoff: the
// entering permanent must be under the Liege's controller's control and
// have the Beast subtype as it enters. "Beast" is a word of the card's
// text (CR 612.2), so a changeling counts. An opponent's Beast does not.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "df63e124-1542-48d6-b255-cf45855f1e93",
		Name:         "Woodland Liege",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			// #9829: the filter as data, for the trigger-order check.
			effects.WithEntrySubtypes(effects.CreatureEnterPaying(effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := effects.EnteredUnderYourControl(ev, source, g, false)
				return ok && c.HasSubtype(source.TextSubtype("Beast"))
			}, "Woodland Liege — draw a card", effects.Do(effects.DrawCards{N: 1})),
				game.CreatureEnterPayoff{Draws: 1, CreatureSubtype: "Beast"}), true, "Beast"),
		},
	})
}
