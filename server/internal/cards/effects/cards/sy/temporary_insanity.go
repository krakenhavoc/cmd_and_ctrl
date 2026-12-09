package cardssy

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Temporary Insanity — Instant {3}{R} (Torment, #5612):
//
//	"Untap target creature with power less than the number of cards in your
//	 graveyard and gain control of it until end of turn. That creature gains
//	 haste until end of turn."
//
// Act of Aggression's theft (ThreatenTheTarget: control until end of turn, the
// untap and haste). The target's power is judged against the caster's
// graveyard both as the spell is cast and as it resolves (CR 608.2b), so a
// target whose power rose, or a graveyard that shrank, makes it illegal.
//
// No simplification.
func init() {
	fewerThanGraveyard := func(g *game.Game, controller uuid.UUID, c game.Card) bool {
		return c.PowerForComparison() < effects.B31GraveyardSize(g, controller)
	}
	effects.Register(effects.Spec{
		OracleID:     "4f9c66f9-f5d4-499d-9325-e779e6612bca",
		Name:         "Temporary Insanity",
		Purpose:      game.Purpose{Answers: game.AnswerRemove | game.AnswerCombatGrant},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature with power less than the number of cards in your graveyard", fewerThanGraveyard),
		OnResolve:    effects.ThreatenTheTarget("Temporary Insanity"),
	})
}
