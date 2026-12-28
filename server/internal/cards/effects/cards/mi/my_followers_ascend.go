package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// My Followers Ascend — Scheme (Duskmourn Commander, GAP7 batch f216, seam
// S7-19, #6479):
//
//	"When you set this scheme in motion, put five +1/+1 counters on a
//	 creature you control and it gains flying and vigilance until end of
//	 turn. If you control no creatures, instead create a 4/4 colorless
//	 Scarecrow artifact creature token with vigilance."
//
// "A creature you control" is not a target: it is chosen as the trigger
// resolves (CR 608.2c), from the creatures the archenemy controls then.
// With none, the Scarecrow is made instead.
//
// No simplification.
func init() {
	const name = "My Followers Ascend"
	effects.Register(effects.Spec{
		OracleID:     "a9215db1-093e-49e4-bb04-9e5c004b4fd7",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerPump},
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion(name+" — put five +1/+1 counters on a creature you control; it gains flying and vigilance until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					var yours []uuid.UUID
					for _, c := range g.BattlefieldCardsForEffect() {
						if c.Controller == item.Controller && c.IsCreature() {
							yours = append(yours, c.InstanceID)
						}
					}
					if len(yours) == 0 {
						return effects.CreateToken{Template: effects.F215ScarecrowToken(), N: 1}.Apply(ctx)
					}
					g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
						Chooser:  item.Controller,
						Source:   item.SourceCardID,
						Question: name + " — choose a creature you control to get five +1/+1 counters, flying and vigilance",
						Cards:    yours,
						Min:      1,
						Max:      1,
						LiveZone: game.ZoneBattlefield,
						ThenKey:  myFollowersAscendPick,
						Asked:    game.NewAskedItem(item),
					})
					return nil
				}),
		},
	})
}

// myFollowersAscendPick grows the chosen creature. An on-disk key: never
// renamed, never reused.
var myFollowersAscendPick = effects.AskedPick("choose-cards/my-followers-ascend-creature", func(ctx *effects.Context, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		return nil
	}
	id := r.Picked[0]
	if err := ctx.Game.AddCounterByForEffect(ctx.Controller(), id, game.CounterPlusOne, 5); err != nil {
		return err
	}
	return effects.UntilEndOfTurn(ctx.AsGroupMember(), id, nil, "My Followers Ascend — flying and vigilance until end of turn",
		game.AddKeywordsMod("flying", "vigilance"))
})
