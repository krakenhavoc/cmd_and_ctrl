package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Isle of Vesuva — Plane — Dominaria (March of the Machine Commander, S82
// gap7 f001, #6479):
//
//	"Whenever a nontoken creature enters, its controller creates a token
//	 that's a copy of that creature.
//	 Whenever chaos ensues, destroy target creature and all other creatures
//	 with the same name as that creature."
//
// A plane (ADR 0216 §6), its abilities controlled by the planar controller
// (CR 901.6). The first watches every nontoken creature that enters, any
// player's; the token is made for that creature's controller and copies its
// copiable values (CR 707.2), as the creature last existed on the
// battlefield if it has left (CR 608.2h). A token copy that enters does not
// trigger it, being a token. The chaos ability (CR 311.7) reads the target's
// name as it resolves and destroys it and every other creature on the
// battlefield with that name, whoever controls them; an indestructible one
// survives.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f017380f-97db-4a36-b111-b257aa17ebaf",
		Name:         "Isle of Vesuva",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.On(game.EventETB, func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
				_, ok := effects.B26NontokenCreatureEntered(ev, g)
				return ok
			}, "Isle of Vesuva — its controller creates a token that's a copy of that creature",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil {
						return nil
					}
					entered, ok := g.LookupCardForEffect(item.Trigger.Event.CardID)
					if !ok {
						return nil
					}
					tmpl, ok := effects.TokenCopyTemplate(g, entered.InstanceID)
					if !ok {
						return nil
					}
					return g.CreateTokensKeyedForEffect(game.TokenCreation{
						Controller: entered.Controller,
						Source:     item.SourceCardID,
						Groups:     []game.TokenGroup{{Template: effects.CopiedToken(tmpl), Count: 1}},
					}, game.KeyedTail{})
				}),
				game.Purpose{Tokens: 1, CreatureTokens: 1}),
			effects.Targeting(effects.TriggerWithPurpose(effects.WheneverChaosEnsues("Isle of Vesuva — destroy target creature and all other creatures with the same name as that creature",
				func(g *game.Game, item *game.StackItem) error {
					return effects.DestroyTargetCreatureAndAllOtherCreaturesWithItsName(effects.NewContext(g, item))
				}),
				game.Purpose{Answers: game.AnswerRemove}),
				effects.TargetCreature("target creature")),
		},
	})
}
