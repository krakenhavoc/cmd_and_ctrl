package cardsp

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Plated Pegasus — Creature — Pegasus {2}{W}, 1/2 (Time Spiral, #5596):
//
//	"Flash
//	 Flying
//	 If a spell would deal damage to a permanent or player, prevent 1 damage
//	 that spell would deal to that permanent or player."
//
// A CR 615 prevention on every damage event whose source is a spell, whoever
// controls it and whatever it hits (Urza's Armor's prevention of 1, without the
// recipient restriction). The source is read as the event took it (the spell on
// the stack), so an ability or a creature is never a spell; each damage event
// loses 1 and damage of 1 is prevented entirely (CR 615.1a). A spell's damage to
// each recipient is its own event, so each loses 1.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "30b99bee-c16e-4936-b688-1a256dd0c196",
		Name:            "Plated Pegasus",
		Purpose:         game.Purpose{Answers: game.AnswerPrevent | game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash", "flying"},
		Replacements: []game.ReplacementEffect{{
			Watches:         []game.EventKind{game.EventDealDamage},
			Prevention:      true,                       // CR 615.1a
			PreventionNames: game.PreventionNamesSource, // CR 801.13b
			AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
				if src == nil || ev.Kind != game.RepEventDamage || ev.DamageAmount <= 0 {
					return false
				}
				ch, ok := effects.DamageSourceCharacteristics(ev, g)
				if !ok {
					return false
				}
				for _, t := range ch.Types {
					if t == "Instant" || t == "Sorcery" {
						return true
					}
				}
				return false
			},
			Replace:      effects.S82OldB317PreventOneOfThatDamage,
			Modification: game.ModifyPrevent(1),
			Controller:   func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID { return src.Controller },
			Label:        "Plated Pegasus — prevent 1 damage that spell would deal",
			RowLabel:     "If a spell would deal damage to a permanent or player, prevent 1 damage that spell would deal to that permanent or player.",
		}},
	})
}
