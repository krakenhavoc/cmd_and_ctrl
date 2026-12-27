package cardsp

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const paladinOfPrahvForecast = "Forecast — {1}{W}, Reveal this card from your hand: Whenever target creature deals damage this turn, you gain that much life."

// paladinOfPrahvGain is the delayed trigger's body: "you gain that much life",
// the amount read off the damage event that fired it.
var paladinOfPrahvGain = game.SimpleDelayedBody("damage/gap5-d073-paladin-of-prahv-gain", func(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	amount := ctx.Trigger().Event.Amount
	if amount <= 0 {
		return nil
	}
	return effects.GainLife{Player: ctx.Controller(), Amount: amount}.Apply(ctx)
})

// Paladin of Prahv — Creature — Human Knight {4}{W}{W}, 3/4 (Dissension, S82
// gap batch d073, #5598):
//
//	"Whenever this creature deals damage, you gain that much life.
//	 Forecast — {1}{W}, Reveal this card from your hand: Whenever target
//	 creature deals damage this turn, you gain that much life. (Activate only
//	 during your upkeep and only once each turn.)"
//
// The first ability is Mourning Thrull's trigger (any damage the Paladin deals,
// the amount actually dealt). Forecast (CR 702.57a) works from the hand
// (Piercing Rays's shape) and sets up a repeating delayed trigger on the
// target creature (Niko Aris's listed-object damage condition, CR 603.7b), so
// each damage event that creature deals this turn gains its controller that
// much life, and a creature that blinks is a new object (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cd30de8a-87ad-4870-a89f-5745d57ada0a",
		Name:         "Paladin of Prahv",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventDealDamage},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return ev.Amount > 0 && ev.Source == source.InstanceID
			},
			Key:        "Paladin of Prahv — you gain that much life",
			AtBatchEnd: effects.ThatMuchDamageDealtAtLeast(1),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.GainLife{Player: item.Controller, Amount: item.Trigger.Event.Amount}.Apply(effects.NewContext(g, item))
			},
		}},
		Activated: []effects.ActivatedAbility{{
			Label:     paladinOfPrahvForecast,
			Zones:     []game.ZoneKind{game.ZoneHand},
			Cost:      effects.Plus(effects.ManaCost("{1}{W}"), game.AbilityCost{RevealThis: true}),
			Targets:   effects.TargetCreature("target creature"),
			Condition: effects.AllConditions(effects.DuringYourUpkeep(), effects.OncePerTurnActivation(paladinOfPrahvForecast)),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				for _, t := range ctx.LegalTargets() {
					if t.Kind != game.TargetCard {
						continue
					}
					return effects.DelayedOnEvent{
						Label:     "Paladin of Prahv — you gain that much life",
						On:        []game.EventKind{game.EventDealDamage},
						Condition: effects.OldB071TheListedObjectDealtDamageCondition,
						Cards:     []uuid.UUID{t.ID},
						Body:      paladinOfPrahvGain,
						Repeats:   true,
					}.Apply(ctx)
				}
				return nil
			},
		}},
	})
}
