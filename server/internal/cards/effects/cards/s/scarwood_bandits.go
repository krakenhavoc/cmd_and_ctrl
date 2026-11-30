package cardss

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Scarwood Bandits — Creature — Human Rogue {2}{G}{G}, 2/2 (The Dark, S82 OLD b858, #5638):
//
//	"Forestwalk
//	 {2}{G}, {T}: Unless an opponent pays {2}, gain control of target artifact for as long as this
//	 creature remains on the battlefield."
//
// The offer goes to every opponent in turn order (any one paying saves the artifact, CR 118.12a);
// the controller is not asked. When none pays, the artifact is taken if it is still a legal target
// and the Bandits are still the creature that activated; the control lasts for as long as that
// object stays on the battlefield (CR 611.2b, 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "7fcc8aab-6f7b-4474-b4e4-58cf4a119b22",
		Name:            "Scarwood Bandits",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"forestwalk"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{G}, {T}: Unless an opponent pays {2}, gain control of target artifact for as long as this creature remains on the battlefield.",
			Purpose: game.Purpose{Answers: game.AnswerRemove},
			Cost:    effects.Plus(effects.ManaCost("{2}{G}"), effects.TapCost()),
			Targets: effects.TargetPermanent("target artifact", effects.Artifact()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.AnyPlayerPays{
					Cost:      "{2}",
					Opponents: true,
					Question:  "Scarwood Bandits — pay {2} to stop it gaining control of the artifact?",
					Then:      scarwoodBanditsUnpaid,
				}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}

var scarwoodBanditsUnpaid = effects.AnyPlayerConsequences("any-player/s82-old-b858-scarwood-bandits-steal",
	nil,
	func(ctx *effects.Context, _ game.AnyPlayerAnswer) error {
		id := effects.FirstLegalBattlefieldTarget(ctx)
		if id == uuid.Nil || effects.SourceIsNewObject(ctx.Game, ctx.Item) || !effects.OnBattlefield(ctx.Game, ctx.Source()) {
			return nil
		}
		return effects.GainControl{Target: id, Duration: effects.ForAsLongAsThisRemainsWindow(ctx.Game, ctx.Item), Label: "Scarwood Bandits — gain control"}.Apply(ctx)
	},
	nil)
