package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Morbid Opportunist — Creature — Human Rogue {2}{B}, 1/3
// (EDHREC rank 251):
//
//	"Whenever one or more other creatures die, draw a card. This
//	 ability triggers only once each turn."
//
// Three shared pieces, none of them new: `AnotherCreatureDied`
// (triggers_common.go) is the "any creature, anyone's, other than
// this one" predicate; `OncePerBatch` (#587) collapses a simultaneous
// death batch — a board wipe — into the one trigger the printed text
// describes; and `b11TriggeredThisTurn` (Exemplar of Light's "only
// once each turn" tally) gates the SECOND death-batch of the turn out
// entirely, which OncePerBatch alone does not do since it only
// dedupes within one batch.
//
// The row declares a draw and DeathPayoff (ADR 0126 §6), as Midnight
// Reaper's does, so the bot keeps it in play and sacrifices around it
// (#4990). The purpose carries no "once each turn", so the bot counts
// it on a second sacrifice in a turn as well; the over-count is one
// DeathPayoff step, and the first death a turn is the one that pays.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "322f44f0-e6da-4ee0-b474-e7d5e9a461c5",
		Name:         "Morbid Opportunist",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WatchingCreaturesLeave(effects.TriggerWithPurpose(effects.OncePerBatch(effects.On(game.EventLTB, func(ev game.Event, source *game.Card, ch game.Characteristic, g *game.Game) bool {
				if !effects.AnotherCreatureDied(ev, source, ch, g) {
					return false
				}
				return !effects.B11TriggeredThisTurn(g, source.InstanceID, morbidOpportunistDrawLabel)
			}, morbidOpportunistDrawLabel, effects.Do(effects.DrawCards{N: 1}))), game.Purpose{Draws: 1, DeathPayoff: true, DeathPayoffOthersOnly: true})),
		},
	})
}

const morbidOpportunistDrawLabel = "Morbid Opportunist — draw a card"
