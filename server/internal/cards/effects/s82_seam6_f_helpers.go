package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Seam6FWhenThisEntersMayProcessElse is OldB305WhenThisEntersMayProcess with
// an "Otherwise, …" branch (Processing Plant): "When this enters, you may put
// a card an opponent owns from exile into that player's graveyard. If you do,
// <then>. Otherwise, <otherwise>." The otherwise branch runs whenever the card
// did not land in a graveyard: no card an opponent owns is in exile, the
// controller declines, or a replacement sends the card elsewhere (CR 608.2c:
// "if you do" reads what actually happened).
func Seam6FWhenThisEntersMayProcessElse(name, keyBase, thenText, otherwiseText string, then, otherwise func(ctx *Context) error) game.TriggeredAbility {
	tail := CardTail("then/"+keyBase+"-then", func(ctx *Context, o game.TailOutcome) error {
		if len(o.IDs) == 0 {
			return otherwise(ctx)
		}
		return then(ctx)
	})
	picked := AskedPick("choose-cards/"+keyBase+"-picked", func(ctx *Context, r game.CardsChosen) error {
		if len(r.Picked) != 1 {
			return otherwise(ctx)
		}
		return ctx.Game.PutCardsIntoGraveyardKeyedForEffect(r.Picked, ctx.ItemTail(tail))
	})
	answer := MayYesNo("confirm/"+keyBase+"-confirm",
		func(ctx *Context, _ game.ConfirmAnswer) error {
			cards := OldB305OpponentExileCards(ctx.Game, ctx.Controller())
			if len(cards) == 0 {
				return otherwise(ctx)
			}
			ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
				Chooser:  ctx.Controller(),
				Source:   ctx.Source(),
				Question: name + " — choose a card an opponent owns in exile to put into its owner's graveyard",
				Cards:    cards,
				Min:      1,
				Max:      1,
				LiveZone: game.ZoneExile,
				ThenKey:  picked,
				Asked:    game.NewAskedItem(ctx.Item),
			})
			return nil
		},
		func(ctx *Context, _ game.ConfirmAnswer) error { return otherwise(ctx) })
	return WhenThisEnters(name+" — you may put a card an opponent owns from exile into that player's graveyard. If you do, "+thenText+". Otherwise, "+otherwiseText,
		func(g *game.Game, item *game.StackItem) error {
			ctx := NewContext(g, item)
			if len(OldB305OpponentExileCards(g, item.Controller)) == 0 {
				return otherwise(ctx)
			}
			return MayChoice{
				Question: name + " — put a card an opponent owns from exile into that player's graveyard? If you do, " + thenText + ". Otherwise, " + otherwiseText + ".",
				Then:     answer,
			}.Apply(ctx)
		})
}
