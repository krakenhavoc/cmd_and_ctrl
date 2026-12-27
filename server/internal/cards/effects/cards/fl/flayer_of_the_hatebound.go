package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Flayer of the Hatebound — Creature — Devil {5}{R}, 4/2:
//
//	"Undying
//	 Whenever this creature or another creature enters from your
//	 graveyard, that creature deals damage equal to its power to any
//	 target."
//
// "Your graveyard" is EventETB.EnteredFromOwner (ADR 0113 amendment
// 2026-10-08), so a creature an opponent returned from THEIR graveyard
// does not trigger it. The entering creature is the damage source. The
// amount is its power when the trigger resolves (a pump in response
// counts), or as it last existed on the battlefield if it has left
// (CR 608.2h), and the damage names it by object, as Warstorm Surge's
// does.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "ba9f3c5d-556f-48d1-8d87-723f7893cfcd",
		Name:            "Flayer of the Hatebound",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordUndying},
		Triggered: []game.TriggeredAbility{{
			Watches:   []game.EventKind{game.EventETB},
			AppliesTo: effects.S82Bro13CreatureEnteredFromYourGraveyard,
			Targets:   effects.TargetAny(),
			Key:       "Flayer of the Hatebound — that creature deals damage equal to its power to any target",
			Effect: func(g *game.Game, item *game.StackItem) error {
				if len(item.Targets) == 0 {
					return nil
				}
				ctx := effects.NewContext(g, item)
				entered, ok := ctx.TriggeringPermanent()
				if !ok {
					return nil
				}
				ref := ctx.Trigger().Object.Ref()
				return effects.DealDamage{
					SourceObject: &ref,
					Target:       item.Targets[0].ID,
					Amount:       max(entered.Power, 0),
				}.Apply(ctx)
			},
		}},
	})
}
