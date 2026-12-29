package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Jace's Capenna — Plane — New Capenna (Unknown Event playtest plane, S82
// seam S8-08, #6479):
//
//	"When you planeswalk here and at the beginning of your upkeep, create a
//	 3/3 white Angel creature token with flying.
//	 Whenever an Angel dies, its controller chooses up to one target
//	 noncreature permanent. Destroy it.
//	 Whenever chaos ensues, create a 3/3 white Angel creature token with
//	 flying for each time the planar die was rolled this turn."
//
// A plane (ADR 0216 slice 4). The Angel trigger watches every player's
// Angel (as it last existed, CR 603.10a). The planar controller controls the
// ability, but the dying Angel's last controller chooses the target
// (OfThatPlayersChoice, read off the leaving event's last-known controller,
// CR 603.3d), its legal set judged for the planar controller (CR 115.1). The
// chaos count is every roll of the planar die this turn, by anyone, by the
// special action or an effect, read as the ability resolves; chaos from an
// effect on a turn with no roll makes none.
//
// No simplification.
const jacesCapennaName = "Jace's Capenna"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "ac410778-30be-4f32-9731-0df2e066871a",
		Name:         jacesCapennaName,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThisAndAtYourUpkeep(jacesCapennaName+" — create a 3/3 white Angel creature token with flying",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("3/3 white Angel with flying"), N: 1})),
			effects.WatchingCreaturesLeave(effects.Targeting(
				effects.On(game.EventLTB, effects.ACreatureOfTypeDied("Angel"), jacesCapennaName+" — its controller chooses up to one target noncreature permanent; destroy it",
					effects.DestroyFirstLegalTarget),
				effects.OfThatPlayersChoice(effects.UpToOneTargetPermanent("up to one target noncreature permanent", effects.Noncreature())))),
			effects.WheneverChaosEnsues(jacesCapennaName+" — create a 3/3 white Angel for each time the planar die was rolled this turn",
				func(g *game.Game, item *game.StackItem) error {
					n := g.PlanarDieRolledThisTurnForEffect()
					if n <= 0 {
						return nil
					}
					return effects.CreateToken{Template: effects.TokenCard("3/3 white Angel with flying"), N: n}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
