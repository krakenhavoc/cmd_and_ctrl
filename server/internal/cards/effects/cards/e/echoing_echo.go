package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Echoing Echo — Sorcery {W} (Unknown Event, S82 gap7 f056, #6479):
//
//	"Target creature and all creatures that share a name with that creature
//	 gain echo {3} until the end of your next turn. (At the beginning of the
//	 upkeep of each of those creature's controllers, if that creature came
//	 under its owner's control since the beginning of their last upkeep,
//	 they sacrifice it unless they pay its echo cost.)"
//
// The creatures are fixed as the spell resolves (CR 611.2c), the target and
// every creature on the battlefield with its name, whoever controls it; each
// gets the shared echo trigger (CR 702.30) for the length of "your next turn".
// The echo trigger asks its own controller, and does nothing to a creature
// that has been under its controller's control since before their last
// upkeep.
//
// No simplification.
func init() {
	const echoGrant = "echoing-echo/echo-3"
	effects.Register(effects.Spec{
		OracleID:     "57c80a60-2a01-4dec-a5cc-6d63c491d793",
		Name:         "Echoing Echo",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		Grants: []effects.AbilityGrant{{
			Key:       echoGrant,
			Triggered: []game.TriggeredAbility{effects.Echo("Echoing Echo", "{3}")},
			Text:      "Echo {3}",
		}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			target, ok := ctx.Game.LookupCardForEffect(id)
			if !ok {
				return nil
			}
			duration := ctx.Game.UntilEndOfYourNextTurnDuration(ctx.Controller())
			for _, c := range ctx.Game.BattlefieldCardsForEffect() {
				if !c.IsCreature() || !game.NamesShared(target, c) {
					continue
				}
				if err := (effects.GrantAbilitiesFor{
					Target:   c.InstanceID,
					Keys:     []string{echoGrant},
					Duration: duration,
					Label:    "Echoing Echo — echo {3} until the end of your next turn",
				}).Apply(ctx.AsGroupMember()); err != nil {
					return err
				}
			}
			return nil
		},
	})
}
