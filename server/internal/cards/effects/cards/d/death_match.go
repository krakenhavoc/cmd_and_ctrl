package cardsd

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Death Match — Enchantment {3}{B} (Onslaught):
//
//	"Whenever a creature enters, that creature's controller may have target
//	 creature of their choice get -3/-3 until end of turn."
//
// Confusion in the Ranks' shape: the entering creature's controller picks
// the target (the trigger-actor clause, ADR 0019 amendment 2026-10-23) and
// answers the "may" (the prompt's Chooser), though Death Match's controller
// controls the ability. Death Match itself is not a creature, so it never
// triggers its own entry.
//
// No simplification.
func init() {
	t := effects.On(game.EventETB, effects.S82OldD041ACreatureEntered, "Death Match — that creature's controller may have target creature of their choice get -3/-3 until end of turn",
		effects.BoostTargetUntilEOT("Death Match — -3/-3", -3, -3))
	t.OptionalPrompt = &game.TriggerOptionalPrompt{
		Question: "Death Match — have target creature of your choice get -3/-3 until end of turn?",
		Chooser: func(ev game.Event, _ *game.Card, g *game.Game) uuid.UUID {
			if c, ok := g.LookupCardForEffect(ev.CardID); ok {
				return c.Controller
			}
			return ev.Actor
		},
	}
	t.Targets = effects.OfThatPlayersChoice(effects.TargetCreature("target creature of their choice"))
	t.Purpose = effects.ForTargets(effects.HarmUntilEOT(0, -3, -3))
	effects.Register(effects.Spec{
		OracleID:     "68d11f97-da97-4738-bb3e-e6730bd014e8",
		Name:         "Death Match",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{t},
	})
}
