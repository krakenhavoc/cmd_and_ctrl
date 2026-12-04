package cardshu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// I Am Never Alone — Scheme (Duskmourn Commander, GAP7 batch f215, seam
// S7-19, #6479):
//
//	"When you set this scheme in motion, create a token that's a copy of
//	 your commander, except it's not legendary."
//
// "Your commander" is the card the archenemy owns with the commander
// designation, wherever it is (CR 903.3, 903.3e). On the battlefield the
// token copies the permanent's copiable values (CR 707.2); anywhere else it
// copies the card as printed. With two commanders the archenemy chooses
// which one, as the effect is applied (CR 702.124e). With none, nothing is
// created. The copy exception removes the legendary supertype (CR 707.9b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9c5c163a-2aae-4e1b-835d-120efed8d2da",
		Name:         "I Am Never Alone",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion("I Am Never Alone — create a token that's a copy of your commander, except it's not legendary",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					commanders := g.YourCommandersForEffect(item.Controller)
					switch len(commanders) {
					case 0:
						return nil
					case 1:
						return iAmNeverAloneCopy(ctx, commanders[0].InstanceID)
					}
					ids := make([]uuid.UUID, len(commanders))
					for i, c := range commanders {
						ids[i] = c.InstanceID
					}
					g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
						Chooser:  item.Controller,
						Source:   item.SourceCardID,
						Question: "I Am Never Alone — choose the commander to copy",
						Cards:    ids,
						Min:      1,
						Max:      1,
						ThenKey:  iAmNeverAloneChosen,
					})
					return nil
				}),
		},
	})
}

// iAmNeverAloneChosen copies the commander the archenemy chose. An on-disk
// key: never renamed, never reused.
var iAmNeverAloneChosen = effects.AskedPick("choose-cards/i-am-never-alone-commander", func(ctx *effects.Context, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		return nil
	}
	return iAmNeverAloneCopy(ctx, r.Picked[0])
})

// iAmNeverAloneCopy creates the token copy of the commander `id`, still a
// commander of the archenemy's, except it isn't legendary.
func iAmNeverAloneCopy(ctx *effects.Context, id uuid.UUID) error {
	g := ctx.Game
	var tmpl game.Card
	found := false
	for _, c := range g.YourCommandersForEffect(ctx.Controller()) {
		if c.InstanceID != id {
			continue
		}
		found = true
		if z := g.FindCardZoneForEffect(id); z != nil && z.Kind == game.ZoneBattlefield {
			if t, ok := effects.TokenCopyTemplate(g, id); ok {
				tmpl = t
				break
			}
		}
		tmpl = effects.TokenCopyTemplateFromCard(c)
	}
	if !found {
		return nil
	}
	tmpl.TypeLine = effects.RemoveLegendaryFromTypeLine(tmpl.TypeLine)
	return effects.CreateTokenCopies(ctx, ctx.Controller(), tmpl, 1)
}
