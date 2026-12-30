package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cradle of Vitality — Enchantment {3}{W} (Shards of Alara; Jumpstart):
//
//	"Whenever you gain life, you may pay {1}{W}. If you do, put a +1/+1
//	 counter on target creature for each 1 life you gained."
//
// Dawn of Hope's trigger (once per life-gain event, lifelink included),
// with a target picked as it goes on the stack: any creature. The
// payment is offered as it resolves, and the paid branch reads the
// amount off the triggering event, so two separate gains are two
// prompts, each for its own amount. A target that left in response
// leaves the trigger with nothing to do (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "956250da-532a-4457-8696-73915be56943",
		Name:         "Cradle of Vitality",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouGainLife("Cradle of Vitality — pay {1}{W} to put a +1/+1 counter on target creature for each 1 life you gained",
				effects.Do(effects.MayPay{
					Cost:     "{1}{W}",
					Question: "Cradle of Vitality — pay {1}{W} to put a +1/+1 counter on the target creature for each 1 life you gained?",
					Then:     cradleOfVitalityPaid,
				})),
				effects.TargetCreature("target creature")),
		},
	})
}

// cradleOfVitalityPaid is the paid half, keyed: the asking trigger, its
// target and its event ride the prompt. One declared step (MayPayStep,
// #8726): as many counters as the life gained, read off the event.
var cradleOfVitalityPaid = effects.MayPayStep("pay-unless/cradle-of-vitality-counters",
	effects.CounterOnChosenTarget{Kind: game.CounterPlusOne, ThatMany: true})
