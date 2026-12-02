package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Iname, Life Aspect — Legendary Creature — Spirit {4}{G}{G}, 4/4 (Champions
// of Kamigawa, #5603):
//
//	"When Iname dies, you may exile it. If you do, return any number of
//	 target Spirit cards from your graveyard to your hand."
//
// Iname as One's dies trigger (OldB587InameDies) with a different payoff: the
// targets are any number (zero included) of Spirit cards in your graveyard,
// chosen as the trigger goes on the stack; "you may exile it" is asked as it
// resolves, and the return runs only if Iname really reached exile. With
// Iname itself among the targets it is gone from the graveyard by then, so
// it is not returned (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cb806239-32bf-4850-be65-239444c347a5",
		Name:         "Iname, Life Aspect",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.Optional(
				effects.WhenThisDies("Iname, Life Aspect — you may exile it; if you do, return any number of target Spirit cards from your graveyard to your hand", func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if z := g.FindCardZoneForEffect(item.SourceCardID); z == nil || z.Kind != game.ZoneGraveyard {
						return nil
					}
					return effects.ExileTarget{Target: item.SourceCardID, ThenTail: ctx.ItemTail(inameLifeAspectExiled)}.Apply(ctx)
				}), "Iname, Life Aspect — exile it?"),
				effects.TargetCardInGraveyard("any number of target Spirit cards from your graveyard", effects.YouOwn(), effects.Subtype("Spirit")).WithCount(0, 0)),
		},
	})
}

// inameLifeAspectExiled is the "if you do" of Iname, Life Aspect's dies
// trigger: it returns every target still in the graveyard to its owner's hand,
// only when Iname reached exile. An on-disk key: never renamed, never reused.
var inameLifeAspectExiled = effects.CardTail("s82-old-d110/iname-life-aspect-exiled-return-spirits", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	return effects.OldB587ReturnTargetsToHand(ctx.Item, ctx)
})
