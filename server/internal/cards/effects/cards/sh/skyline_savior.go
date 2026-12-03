package cardssh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Skyline Savior — Creature — Angel {1}{W}{W}, 3/4 (Alchemy: Streets of New
// Capenna, S82 GAP7 f130, #6479):
//
//	"Flying
//	 When this creature enters, return a permanent you control to its owner's
//	 hand. If it's a non-Angel creature card, it perpetually gets +1/+1, gains
//	 flying, and becomes an Angel in addition to its other types."
//
// The permanent is a choice (not a target) among every permanent the
// controller has, the Savior itself included, so a lone Savior may bounce
// itself. The return is the pick's continuation: only when the card really
// reached a hand, and is then a non-Angel creature card there (a token ceases
// to exist and gets nothing, CR 111.7), do the three perpetual changes go on it
// (S7-04): +1/+1, the flying keyword, and the Angel subtype.
//
// No simplification.
func init() {
	angelTail := effects.CardTail("skyline-savior/angelify", func(ctx *effects.Context, o game.TailOutcome) error {
		for _, id := range o.IDs {
			c, ok := ctx.Game.LookupCardForEffect(id)
			if !ok || !c.IsCreature() || c.HasSubtype(ctx.TextSubtype("Angel")) {
				continue
			}
			if err := effects.PerpetuallyModifyCard(ctx, id, game.ModifyPTMod(1, 1), game.AddSubtypesMod(ctx.TextSubtype("Angel"))); err != nil {
				return err
			}
			if err := ctx.Game.GainKeywordPerpetuallyForEffect(id, "flying"); err != nil {
				return err
			}
		}
		return nil
	})
	pick := game.RegisterChooseCardsThen("choose-cards/skyline-savior-return", func(g *game.Game, r game.CardsChosen) error {
		if len(r.Picked) == 0 || r.Asked == nil {
			return nil
		}
		ctx := effects.NewContext(g, r.Asked)
		return effects.BounceToHand{Target: r.Picked[0], ThenTail: ctx.ItemTail(angelTail)}.Apply(ctx)
	})
	effects.Register(effects.Spec{
		OracleID:        "7a10f50a-69dc-48a6-96c0-da4172eb8b81",
		Name:            "Skyline Savior",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Skyline Savior — return a permanent you control to its owner's hand; if it's a non-Angel creature card, it perpetually gets +1/+1, gains flying, and becomes an Angel in addition to its other types",
				func(g *game.Game, item *game.StackItem) error {
					var ids []uuid.UUID
					for _, c := range g.BattlefieldCardsForEffect() {
						if c.Controller == item.Controller {
							ids = append(ids, c.InstanceID)
						}
					}
					if len(ids) == 0 {
						return nil
					}
					g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
						Chooser:  item.Controller,
						Source:   item.SourceCardID,
						Question: "Skyline Savior — return a permanent you control to its owner's hand",
						Cards:    ids,
						Min:      1,
						Max:      1,
						LiveZone: game.ZoneBattlefield,
						ThenKey:  pick,
						Asked:    game.NewAskedItem(item),
					})
					return nil
				}),
		},
	})
}
