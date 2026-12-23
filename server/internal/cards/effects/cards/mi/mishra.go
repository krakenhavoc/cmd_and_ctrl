package cardsmi

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mishra — Vanguard (Vanguard series, hand +0, life -3):
//
//	"If a creature you control would deal damage, it deals double that damage
//	 instead."
//
// A replacement effect of a vanguard, working from its owner's command zone (CR
// 902.7, ADR 0232): Angrath's Marauders' doubler (CR 614.1, 614.6) narrowed to a
// creature its owner controls, read through the source's last-known
// characteristics (CR 608.2h) so a creature that has left still counts as it
// was, combat damage and burn alike, to a player or a permanent. Damage from a
// noncreature source, or from an opponent's creature, is unchanged. No
// simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5ad380b9-18e0-4613-859d-8a378c4dfebd",
		Name:         "Mishra",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{{
			Watches:  []game.EventKind{game.EventDealDamage},
			RowLabel: "If a creature you control would deal damage, it deals double that damage instead.",
			AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
				if ev.Kind != game.RepEventDamage || ev.DamageAmount <= 0 {
					return false
				}
				ch, ok := effects.DamageSourceCharacteristics(ev, g)
				return ok && ch.Controller == src.Controller && slices.Contains(ch.Types, "Creature")
			},
			Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
				ev.DamageAmount *= 2
				return nil
			},
			Modification: game.ModifyMultiply(2),
			Label:        "Mishra: double that damage",
			Controller:   func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID { return src.Controller },
		}},
	})
}
