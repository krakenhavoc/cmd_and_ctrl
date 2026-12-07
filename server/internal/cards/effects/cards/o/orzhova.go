package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Orzhova — Plane — Ravnica (Planechase, S82 seam S8-08, #6479):
//
//	"When you planeswalk away from Orzhova, each player returns all creature
//	 cards from their graveyard to the battlefield.
//	 Whenever chaos ensues, for each opponent, exile up to one target creature
//	 card from that player's graveyard."
//
// A plane (ADR 0216 slice 4). Planeswalking away is a trigger of the plane
// as it leaves (CR 901.7); its controller is the planar controller who
// planeswalked, and every player's creature cards return at once, each under
// its owner's control (Twilight's Call's sentence). The chaos ability (CR
// 311.7) has one "up to one" clause per opponent, each bound to that
// opponent's graveyard by turn order (PerOpponentGraveyardClauses), so the
// planar controller chooses at most one creature card from each opponent's
// graveyard and none from their own; each card still in that graveyard as it
// resolves is exiled (CR 608.2b).
//
// No simplification.
const orzhovaName = "Orzhova"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "c7241e4b-d2c7-4801-96a3-91bb998953a1",
		Name:         orzhovaName,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkAwayFromThis(orzhovaName+" — each player returns all creature cards from their graveyard to the battlefield",
				effects.EachPlayerReturnsAllCreatureCardsFromTheirGraveyard),
			effects.Targeting(
				effects.WheneverChaosEnsues(orzhovaName+" — for each opponent, exile up to one target creature card from that player's graveyard",
					effects.ExileTargetCards),
				effects.PerOpponentGraveyardClauses("creature card", effects.Creature())),
		},
	})
}
