package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Fiery Inscription — Enchantment {2}{R}:
//
//	"When this enchantment enters, the Ring tempts you.
//	 Whenever you cast an instant or sorcery spell, this enchantment
//	 deals 2 damage to each opponent."
//
// The second ability is Guttersnipe's: it triggers on the cast (CR
// 601.2i), so it resolves before the spell does.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "111889d4-bcca-4b1f-ad48-3077e2f5136f",
		Name:         "Fiery Inscription",
		Purpose:      game.Purpose{RingTempts: 1},
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Fiery Inscription — the Ring tempts you", effects.Do(effects.TheRingTemptsYou{})),
			effects.CastPaying(effects.On(game.EventCast, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.InstantOrSorceryCastByYou(ev, source, g)
			}, "Fiery Inscription — 2 damage to each opponent", effects.Do(effects.DamageEachOpponent{N: 2})),
				game.CastPayoff{Spells: game.CastPayoffInstantOrSorcery, DamageEachOpponent: 2}),
		},
	})
}
