package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Soul Drainer — {5}{B} Creature — Giant Wizard 4/5 (Unknown Event, S82
// gap7 f070, #6479):
//
//	"Deathtouch
//	 When Soul Drainer enters the battlefield, destroy target commander an
//	 opponent controls. Remove all commander damage that commander dealt to
//	 you."
//
// The commander damage total (CR 903.10a) is set back to zero for the
// target, read by its card identity before the destroy; it is cleared
// whether or not the destroy happens (an indestructible commander still
// loses its damage). A target that is illegal at resolution fizzles both
// sentences (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "a0d90dcb-5e10-48bf-b147-bab06223c491",
		Name:            "Soul Drainer",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"deathtouch"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Soul Drainer — destroy target commander an opponent controls and remove the commander damage it dealt to you",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, t := range ctx.LegalTargets() {
						if t.Kind != game.TargetCard {
							continue
						}
						g.ForgetCommanderDamageForEffect(item.Controller, t.ID)
						return (effects.DestroyTarget{Target: t.ID}).Apply(ctx)
					}
					return nil
				}),
				effects.BattlefieldSpec("permanent", "target commander an opponent controls", effects.And(effects.ACommander(), effects.OpponentControls()))),
		},
	})
}
