package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Doomwake Giant — Enchantment Creature — Giant {4}{B}, 4/6 (Secrets of
// Strixhaven Commander reprint, #4834):
//
//	"Constellation — Whenever this creature or another enchantment you
//	 control enters, creatures your opponents control get -1/-1 until
//	 end of turn."
//
// Constellation is Grim Guardian's condition (the Giant's own entry, or
// another enchantment entering under your control). The creatures are
// the ones your opponents control as the trigger resolves, locked then
// (CR 611.2c): one that enters later in the turn is not shrunk.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ba069664-9f92-47c7-b556-9e5143a22579",
		Name:         "Doomwake Giant",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepMinus, Amount: 1, OpponentsOnly: true}},
		Triggered: []game.TriggeredAbility{
			// #9961: the filter as data, for the trigger-order check.
			effects.WithEntryEnchantment(effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B30SelfOrAnotherEnchantmentYouControlEntered(ev, source, g)
			}, "Doomwake Giant — creatures your opponents control get -1/-1 until end of turn (constellation)",
				effects.Do(effects.BoostUntilEOT{
					Match:     effects.And(effects.Creature(), effects.OpponentControls()),
					Power:     -1,
					Toughness: -1,
					Label:     "Doomwake Giant — -1/-1 until end of turn",
				}))),
		},
	})
}
