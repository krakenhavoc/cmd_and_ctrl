package cardsd

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Daunting Defender — Creature — Human Cleric {4}{W}, 3/3 (Onslaught):
//
//	"If a source would deal damage to a Cleric creature you control,
//	 prevent 1 of that damage."
//
// A prevention static on the recipient (CR 615.1a): it takes 1 off each
// damage event aimed at a Cleric creature its controller controls, the
// Defender itself included, and cancels the event when nothing is left.
// The Cleric word is read through the source's changed words (CR 612.2).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "618f29e1-0ea0-4457-91a6-7210f7619c9a",
		Name:         "Daunting Defender",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{{
			Watches:         []game.EventKind{game.EventDealDamage},
			Prevention:      true,                          // CR 615.1a
			PreventionNames: game.PreventionNamesRecipient, // CR 801.13b
			AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
				if ev.Kind != game.RepEventDamage || ev.DamageAmount <= 0 || src == nil {
					return false
				}
				c, ok := g.LookupCardForEffect(ev.DamageTarget)
				return ok && c.IsCreature() && g.Battlefield.Contains(ev.DamageTarget) &&
					c.Controller == src.Controller && c.HasSubtype(src.TextSubtype("Cleric"))
			},
			Replace:      effects.S82OldB317PreventOneOfThatDamage,
			Modification: game.ModifyPrevent(1),
			Controller:   func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID { return src.Controller },
			Label:        "Daunting Defender — prevent 1 of that damage",
		}},
	})
}
