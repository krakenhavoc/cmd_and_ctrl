package cardsth

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Thunderstaff — Artifact {3} (Commander 2013, S82 gap batch c016, #5560):
//
//	"As long as this artifact is untapped, if a creature would deal combat
//	 damage to you, prevent 1 of that damage.
//	 {2}, {T}: Attacking creatures get +1/+0 until end of turn."
//
// Orbs of Warding's prevention (CR 615.1a), limited to combat damage and live on
// the artifact being untapped as the damage would be dealt: each creature's
// combat damage is its own event and loses 1, and damage of 1 is prevented
// entirely. Tapping it for its own ability turns the prevention off. The pump is
// Contested War Zone's: every attacking creature, whoever controls it, as it
// resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1a88a378-051c-42b4-bd0e-9c40ae8efea6",
		Name:         "Thunderstaff",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{{
			Watches:         []game.EventKind{game.EventDealDamage},
			Prevention:      true,                     // CR 615.1a
			PreventionNames: game.PreventionNamesBoth, // CR 801.13b
			AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
				if src == nil || src.Tapped || ev.Kind != game.RepEventDamage || !ev.IsCombatDamage ||
					ev.DamageAmount <= 0 || ev.DamageTarget != src.Controller {
					return false
				}
				ch, ok := effects.DamageSourceCharacteristics(ev, g)
				return ok && slices.Contains(ch.Types, "Creature")
			},
			Replace:      effects.S82OldB317PreventOneOfThatDamage,
			Modification: game.ModifyPrevent(1),
			Controller:   func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID { return src.Controller },
			Label:        "Thunderstaff — prevent 1 of that damage",
			RowLabel:     "As long as this artifact is untapped, if a creature would deal combat damage to you, prevent 1 of that damage.",
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, {T}: Attacking creatures get +1/+0 until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerPump},
			Cost:    effects.Plus(effects.ManaCost("{2}"), effects.TapCost()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.BoostUntilEOT{Match: effects.AttackingCreature(), Power: 1, Label: "Thunderstaff — attacking creatures get +1/+0"}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
