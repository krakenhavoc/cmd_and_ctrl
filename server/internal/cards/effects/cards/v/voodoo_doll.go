package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Voodoo Doll — Artifact {6} (Legends, #5639; S82 seam defined-x-from-board,
// #5458):
//
//	"At the beginning of your upkeep, put a pin counter on this artifact.
//	 At the beginning of your end step, if this artifact is untapped,
//	 destroy this artifact and it deals damage to you equal to the number
//	 of pin counters on it.
//	 {X}{X}, {T}: This artifact deals damage equal to the number of pin
//	 counters on it to any target. X is the number of pin counters on this
//	 artifact."
//
// The upkeep trigger is Infinite Hourglass's counter. The end-step "if" is
// an intervening one (CR 603.4): checked as the step begins and again as the
// trigger resolves, both against the Doll as it is, or as it last existed
// once it has left (CR 608.2h). The damage is dealt whether or not the
// destruction happens (a regenerated Doll still deals it), sized by the pin
// counters it had before it was destroyed.
//
// The {X}{X} is defined by the text (CR 107.3c), so the activator doesn't
// choose X: the cost is two generic mana per pin counter as the activation is
// announced (XXIsTheNumberOfCountersOnThis), and the damage is the counters
// as the ability resolves, read off the Doll as it last existed if it has
// left (CR 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4d330c40-3d72-4528-a254-d036683958d3",
		Name:         "Voodoo Doll",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Voodoo Doll — put a pin counter on this artifact", effects.PutACounterOnThis(voodooDollPin)),
			effects.InterveningIf(effects.CondBoard{Name: "this artifact is untapped", Test: voodooDollUntapped},
				effects.AtYourEndStep("Voodoo Doll — destroy this artifact and it deals damage to you equal to its pin counters", voodooDollEndStep)),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{X}{X}, {T}: This artifact deals damage equal to the number of pin counters on it to any target. X is the number of pin counters on this artifact.",
			Cost:    effects.Plus(effects.XXIsTheNumberOfCountersOnThis(voodooDollPin), effects.TapCost()),
			Targets: effects.TargetAny(),
			Purpose: effects.ForTargets(game.TargetPurpose{Slot: 0, DamageIsX: true}),
			Effect: effects.SourceDealsComputedDamageToEachLegalTarget(func(ctx *effects.Context) int {
				return voodooDollPins(ctx)
			}),
		}},
	})
}

// voodooDollPin is the pin counter, a kind with no rule of its own (CR 122.1).
const voodooDollPin = "pin"

// voodooDollPins is the pin counters on the Doll as it is, or as it last
// existed on the battlefield (CR 608.2h).
func voodooDollPins(ctx *effects.Context) int {
	self, ok := ctx.SourcePermanent()
	if !ok {
		return 0
	}
	return self.Counters[voodooDollPin]
}

// voodooDollUntapped is the intervening "if this artifact is untapped".
func voodooDollUntapped(ctx *effects.Context) bool {
	self, ok := ctx.SourcePermanent()
	return ok && !self.Tapped
}

// voodooDollEndStep destroys the Doll and has it deal its controller damage
// equal to its pin counters, counted before it is destroyed.
func voodooDollEndStep(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	pins := voodooDollPins(ctx)
	if err := effects.DestroyThisPermanent(false)(g, item); err != nil {
		return err
	}
	return effects.DealDamage{Source: item.SourceCardID, Target: ctx.Controller(), Amount: pins}.Apply(ctx)
}
