package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Momir Vig, Simic Visionary Avatar — Vanguard (MTGO Vanguard, hand +0,
// life +4):
//
//	"{X}, Discard a card: Create a token that's a copy of a creature card
//	 with mana value X chosen at random. Activate only as a sorcery and only
//	 once each turn."
//
// An activated ability of a vanguard, from its owner's command zone (CR
// 902.7, ADR 0232). The creature card is drawn from the C2 catalog (Q2 a,
// S7-17) with mana value exactly X, from the keyed pick stream, and the token
// copies its printed values (CR 707.2, seam S8-03). A mana value no catalog
// creature has makes nothing (CR 608.2b). No simplification.
func init() {
	const label = "{X}, Discard a card: Create a token that's a copy of a creature card with mana value X chosen at random. Activate only as a sorcery and only once each turn."
	effects.Register(effects.Spec{
		OracleID:     "2057571e-3ee0-4100-8fd9-00dedb8a0b2f",
		Name:         "Momir Vig, Simic Visionary Avatar",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		Activated: []effects.ActivatedAbility{{
			Label:        label,
			Zones:        effects.VanguardZone,
			Purpose:      game.Purpose{Tokens: 1, CreatureTokens: 1},
			Cost:         effects.Plus(effects.ManaCost("{X}"), effects.DiscardACard()),
			SorcerySpeed: true,
			Condition:    effects.OncePerTurnActivation(label),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				return effects.CreateTokenCopyOfRandomCatalogCard(ctx, effects.RandomCreatureWithManaValue(ctx.X()))
			},
		}},
	})
}
