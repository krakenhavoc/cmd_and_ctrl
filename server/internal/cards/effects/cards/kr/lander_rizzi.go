package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lander Rizzi — Legendary Artifact Creature — Lander Rogue {X}{G}{G}, 1/1
// (Unknown Event playtest, gap7 f062, #6479):
//
//	"When Lander enters, create X lander tokens (They're artifacts with "{2}, {T},
//	 Sacrifice this token: Search you library for a basic land card, put it onto
//	 the battlefield tapped, then shuffle.)
//	 Landerfall — Whenever a lander you control enters, put a +1/+1 counter on
//	 Lander.
//	 {2}, {T}, Sacrifice Lander: Search you library for a basic land card, put it
//	 onto the battlefield tapped, then shuffle."
//
// Mutagen Man's enters trigger: X is read from the cast as the trigger is put on
// the stack and carried on the item (CR 107.3m). The tokens are Horizon
// Explorer's Landers. Landerfall watches every permanent that is a Lander entering
// under its controller's control, the tokens and Lander Rizzi itself (it is a
// Lander), the type read as the permanent entered (CR 603.6a); the counter goes on
// Rizzi only while it is still the same permanent. The activated ability is the
// token's search with Rizzi's own tap and sacrifice, so a Rizzi that has not been
// under its controller's control since the turn began cannot pay the {T}.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a8786e37-8985-4406-b39f-af7017f11e10",
		Name:         "Lander Rizzi",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			{
				Watches:   []game.EventKind{game.EventETB},
				AppliesTo: effects.Self,
				Key:       "Lander Rizzi — create X lander tokens",
				Build: func(_ game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) *game.StackItem {
					item := game.NewTriggeredItem(source, "Lander Rizzi — create X lander tokens")
					item.Params.Amount = source.CastX()
					return item
				},
				Effect: effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					x := ctx.Item.Params.Amount
					if x <= 0 {
						return nil
					}
					return effects.CreateToken{Template: effects.B16LanderToken(), N: x}.Apply(ctx)
				})),
			},
			effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := effects.EnteredUnderYourControl(ev, source, g, false)
				return ok && c.HasSubtype("Lander")
			}, "Lander Rizzi — Landerfall: put a +1/+1 counter on Lander Rizzi",
				effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1})),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, {T}, Sacrifice Lander: Search you library for a basic land card, put it onto the battlefield tapped, then shuffle.",
			Cost:    effects.Plus(effects.ManaCost("{2}"), effects.TapCost(), effects.SacrificeThis()),
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.B07SearchBasicOntoBattlefield(g, item, item.Controller, true, false,
					"Lander Rizzi — a basic land, onto the battlefield tapped")
			},
		}},
	})
}
