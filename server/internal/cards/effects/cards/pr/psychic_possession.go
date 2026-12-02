package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Psychic Possession — Enchantment — Aura {2}{U}{U} (Dissension, S82 gap batch
// d074, #5598):
//
//	"Enchant opponent
//	 Skip your draw step.
//	 Whenever enchanted opponent draws a card, you may draw a card."
//
// Archnemesis's "Enchant opponent" (Card.AttachedTo names the seat) with
// Solitary Confinement's skip of the Aura controller's draw step, a CR 614
// replacement that lasts as long as the Aura is on the battlefield (CR 113.6).
// The trigger watches EventDrawCard, which fires once per card, so a
// seven-card draw is seven triggers, each a "you may draw a card" for the
// Aura's controller (CR 603.5; a draw limit stops the offer, OptionalDraw).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d2458d63-c627-4e75-8bda-23bca38cae93",
		Name:         "Psychic Possession",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantPlayer(effects.Opponent()),
		Replacements: []game.ReplacementEffect{effects.SkipYourDrawStep()},
		Triggered: []game.TriggeredAbility{
			effects.OptionalDraw(effects.On(game.EventDrawCard, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return source.AttachedTo.Kind == game.TargetPlayer && source.AttachedTo.ID == ev.Actor
			}, "Psychic Possession — you may draw a card", effects.Do(effects.DrawCards{N: 1})),
				"Psychic Possession — draw a card?", 1),
		},
	})
}
