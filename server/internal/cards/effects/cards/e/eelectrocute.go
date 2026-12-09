package cardse

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Eelectrocute — Instant {1}{R} (Unfinity, S82 gap batch f049, #6479):
//
//	"Eelectrocute deals 2 damage to any target.
//	 You may cast this card from your graveyard as long as you've rolled a 6
//	 this turn. If you cast it this way and it would be put into your
//	 graveyard, exile it instead."
//
// The graveyard opens only while its owner has rolled a 6 this turn
// (CastableZonesIf, Mayhem's shape), and the offer that claims it is the
// card's own mana cost with Flashback's exile on leaving the stack. Both ask
// the same pure question of the turn's events: a die of that player showing a
// result of 6, its natural roll plus the instruction's modifier (CR 706.2),
// on any die that has numbers (a planar die has none).
//
// No simplification.
func init() {
	const key = "eelectrocute-graveyard"
	effects.Register(effects.Spec{
		OracleID:     "8c56530b-098a-4afd-9022-76bfaa1f6a7c",
		Name:         "Eelectrocute",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetAny(),
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.DamageToTarget(0, 2)), game.AnswerRemove),
		OnResolve:    effects.DamageToFirstTargetStep(2),
		CastableZonesIf: []game.ConditionalCastZone{{
			Zone: game.ZoneGraveyard,
			Cond: func(g *game.Game, owner uuid.UUID, _ game.Card) bool { return effects.RolledASixThisTurn(g, owner) },
		}},
		AlternativeCosts: []game.AlternativeCost{{
			Key:                 key,
			Label:               "Cast from your graveyard—{1}{R}",
			ManaCost:            "{1}{R}",
			FromZone:            game.ZoneGraveyard,
			ExileOnLeavingStack: true,
			Condition:           effects.RolledASixThisTurn,
		}},
	})
}
