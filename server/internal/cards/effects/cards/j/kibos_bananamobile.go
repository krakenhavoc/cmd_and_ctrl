package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Kibo's Bananamobile — Legendary Artifact — Vehicle {5}, 6/6 (Unknown Event
// playtest, gap7 f061, #6479):
//
//	"When this Vehicle enters, create three colorless artifact tokens named
//	 Banana with "{T}, Sacrifice this token: Add {R} or {G}. You gain 2 life."
//	 Whenever you sacrifice a Banana, you may have it deal 2 damage to target
//	 attacking creature.
//	 Crew 1"
//
// The Banana is Kibo, Uktabi Prince's token. The trigger fires once for each
// Banana its controller sacrifices (a Banana sacrificed to its own mana
// ability included), judged by the name the permanent had as it last existed
// (CR 603.10a); the target is chosen as the trigger goes on the stack and the
// "you may" is asked as it resolves (CR 603.5). The sacrificed Banana is the
// source of the damage, on its last-known information (CR 113.7a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bfc26b4c-8701-4c1d-88bd-2b872168cf84",
		Name:         "Kibo's Bananamobile",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Kibo's Bananamobile — create three Banana tokens",
				effects.Do(effects.CreateToken{Template: effects.GapB154BananaToken(), N: 3})),
			effects.Optional(effects.Targeting(effects.On(game.EventSacrifice, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Kind != game.EventSacrifice || ev.Actor != source.Controller {
					return false
				}
				c, ok := g.LookupCardForEffect(ev.CardID)
				return ok && c.Name == "Banana"
			}, "Kibo's Bananamobile — the Banana deals 2 damage to target attacking creature",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, t := range ctx.LegalTargets() {
						if t.Kind == game.TargetCard {
							return g.DealDamageToCreatureForEffect(item.Trigger.Event.CardID, t.ID, 2)
						}
					}
					return nil
				}),
				effects.TargetCreature("target attacking creature", effects.AttackingCreature())),
				"Kibo's Bananamobile — have the Banana deal 2 damage to target attacking creature?"),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "Crew 1",
			Cost:    effects.CrewCost(1),
			Purpose: game.Purpose{Answers: game.AnswerAnimate},
			Effect:  effects.CrewEffect("Kibo's Bananamobile"),
		}},
	})
}
