package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Bone Rattler — Creature — Skeleton {3}{B}{B}, 4/4 (Mystery Booster 2
// playtest, S82 gap7 f171, #6479):
//
//	"When Bone Rattler is put into your graveyard from anywhere, exile it.
//	 When you do, create four Reassembling Skeleton token cards and put
//	 them into your graveyard."
//
// The graveyard trigger is its owner's (a card in a graveyard has no
// controller, CR 108.4), so "your graveyard" is the one it was put into.
// It exiles the card only if it is still there as the object the trigger
// saw (CR 400.7); "When you do" is a reflexive trigger (CR 603.12) that
// exists only if the exile happened. The Skeletons are token cards
// (S7-11, game/token_card.go): cards in the graveyard, each able to return
// itself with its own "{1}{B}: Return this card from your graveyard to
// the battlefield tapped", and a token while on the battlefield.
func init() {
	t := effects.WhenThisIsPutIntoAGraveyardFromAnywhere("Bone Rattler — exile it", boneRattlerExile)
	t.Build = func(_ game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, "Bone Rattler — exile it")
		item.Params.Object = game.ObjectRef{ID: source.InstanceID, Epoch: source.ObjectEpoch}
		return item
	}
	effects.Register(effects.Spec{
		OracleID:     "52014814-4086-465c-9a2e-a63aebc53d66",
		Name:         "Bone Rattler",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{t},
	})
	effects.CheckTokenCards("Bone Rattler", boneRattlerSkeletons)
}

var boneRattlerSkeletons = effects.CreateTokenCards{Name: "Reassembling Skeleton", N: 4, Zone: game.ZoneGraveyard}

func boneRattlerExile(g *game.Game, item *game.StackItem) error {
	// SourceIsNewObject answers only for a permanent; the card here is
	// judged by the graveyard object the trigger stamped.
	if !effects.ThisCardStillInTheGraveyard(g, item) || effects.SourceIsNewObject(g, item) {
		return nil
	}
	ctx := effects.NewContext(g, item)
	return g.ExileCardKeyedForEffect(item.SourceCardID, ctx.ItemTail(boneRattlerExiled))
}

var boneRattlerExiled = effects.CardTail("s82-gap7-f171/bone-rattler-exiled", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		if z := ctx.Game.FindCardZoneForEffect(id); z != nil && z.Kind == game.ZoneExile && id == ctx.Source() {
			return effects.WhenYouDo("Bone Rattler — create four Reassembling Skeleton token cards and put them into your graveyard",
				boneRattlerSkeletonsBody).Apply(ctx)
		}
	}
	return nil
})

var boneRattlerSkeletonsBody = game.SimpleDelayedBody("s82-gap7-f171/bone-rattler-skeletons", func(g *game.Game, item *game.StackItem) error {
	return boneRattlerSkeletons.Apply(effects.NewContext(g, item))
})
