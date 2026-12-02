package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ketria — Plane — Ikoria (March of the Machine Commander, S82 gap7 f002,
// #6479):
//
//	"When you planeswalk to Ketria and at the beginning of your upkeep, put
//	 your choice of a vigilance, menace, or trample counter on target
//	 creature you control.
//	 Whenever chaos ensues, exile cards from the top of your library until
//	 you exile a nonland permanent card. Put that card onto the battlefield
//	 or into your hand."
//
// A plane (ADR 0216 §6), controlled by the planar controller (CR 901.6). The
// first is ONE triggered ability with two trigger conditions; its target is
// chosen as it goes on the stack and the counter kind as it resolves (a keyed
// option pick). The counters are keyword counters the engine reads (CR
// 122.1b). The chaos ability (CR 311.7) is Illuna's run: exile until the
// first nonland permanent card, then battlefield or hand for it (a keyed
// yes/no); the other exiled cards stay in exile.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f3b27908-ca10-4793-ab8e-6639c73cfadd",
		Name:         "Ketria",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenYouPlaneswalkToThisAndAtYourUpkeep("Ketria — put your choice of a vigilance, menace, or trample counter on target creature you control",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					t, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					return effects.PutChosenCounterOn(ctx, ctx.Controller(), t,
						"Ketria — put your choice of a vigilance, menace, or trample counter on the creature",
						[]string{game.CounterVigilance, game.CounterMenace, game.CounterTrample})
				}),
				effects.TargetCreature("target creature you control", effects.YouControl())),
			effects.WheneverChaosEnsues("Ketria — exile cards from the top of your library until you exile a nonland permanent card; put it onto the battlefield or into your hand",
				effects.F002ExileUntilNonlandPermanentThenBattlefieldOrHand),
		},
	})
}
