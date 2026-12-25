package cardsx

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Your Mistake Is My Triumph — Scheme (Duskmourn Commander, GAP7 batch f218,
// seam S7-19, #6479):
//
//	"When you set this scheme in motion, each player mills three cards. Then
//	 you put a permanent card from among the milled cards onto the
//	 battlefield under your control."
//
// Gyruda's shape: every live seat mills three in APNAP order (CR 101.4), each
// mill settling before the next, and the keyed tail is told every card that
// reached a graveyard. Of those still in a graveyard the permanent cards are
// offered in one prompt and the archenemy must pick one, from any owner's
// graveyard; it enters under their control (CR 110.2). Nothing is targeted.
// With no permanent card among them nothing enters.
//
// No simplification.
func init() {
	const name = "Your Mistake Is My Triumph"
	effects.Register(effects.Spec{
		OracleID:     "bbfc5f40-5415-42be-bdf1-2409177d4133",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion(name+" — each player mills three cards; put a permanent card from among the milled cards onto the battlefield under your control",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.MillEachPlayerInTurn(ctx, effects.ApnapPlayers(g), effects.ConstantMill(3), ctx.ItemTail(yourMistakeIsMyTriumphMilled))
				}),
		},
	})
}

// yourMistakeIsMyTriumphMilled asks the archenemy for one permanent card among
// the milled cards. An on-disk key: never renamed, never reused.
var yourMistakeIsMyTriumphMilled = effects.CardTail("tail/your-mistake-is-my-triumph-milled", func(ctx *effects.Context, o game.TailOutcome) error {
	var candidates []uuid.UUID
	for _, id := range o.IDs {
		z := ctx.Game.FindCardZoneForEffect(id)
		if z == nil || z.Kind != game.ZoneGraveyard {
			continue
		}
		if c, ok := ctx.Game.LookupCardForEffect(id); ok && c.IsPermanent() && !c.IsToken() {
			candidates = append(candidates, id)
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:     ctx.Controller(),
		Source:      ctx.Source(),
		Question:    "Your Mistake Is My Triumph — put a permanent card from among the milled cards onto the battlefield under your control",
		Destination: game.ChooseOntoBattlefield, // #8329
		Cards:       candidates,
		Min:         1,
		Max:         1,
		ThenKey:     yourMistakeIsMyTriumphPicked,
		Asked:       game.NewAskedItem(ctx.Item),
	})
	return nil
})

// yourMistakeIsMyTriumphPicked puts the chosen card onto the battlefield
// under the archenemy's control. An on-disk key.
var yourMistakeIsMyTriumphPicked = effects.ItemChoice("choose-cards/your-mistake-is-my-triumph-reanimate", func(ctx *effects.Context, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		return nil
	}
	return effects.ReturnFromGraveyard{Target: r.Picked[0], Dest: game.ZoneBattlefield, Controller: ctx.Controller()}.Apply(ctx)
})
