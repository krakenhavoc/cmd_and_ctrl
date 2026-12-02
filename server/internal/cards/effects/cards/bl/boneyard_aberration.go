package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Boneyard Aberration — Creature — Skeleton Dog {4}{B}, 3/3 (Jumpstart:
// Historic Horizons 2021 digital, Arena Alchemy; #6479):
//
//	"When Boneyard Aberration dies, exile it. If you do, conjure three cards
//	 named Reassembling Skeleton into your graveyard."
//
// The exile is the trigger's first instruction and reaches its card in the
// graveyard; "if you do" is the exile's own continuation, told the card only
// when it really reached exile (a card that left the graveyard in response,
// or was exiled by a replacement elsewhere, conjures nothing).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2afc161c-f627-4e9e-a70f-badc99415a0b",
		Name:         "Boneyard Aberration",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisDies("Boneyard Aberration — exile it; if you do, conjure three cards named Reassembling Skeleton into your graveyard",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.ExileTarget{Target: ctx.Source(), ThenTail: ctx.Tail(boneyardAberrationConjure)}.Apply(ctx)
				}),
		},
	})
}

// boneyardAberrationConjure is "if you do, conjure three cards named
// Reassembling Skeleton into your graveyard", told the card exiled. An
// on-disk key: never renamed, never reused.
var boneyardAberrationConjure = effects.CardTail("conjure/boneyard-aberration-skeletons", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	skeleton := "Reassembling Skeleton"
	return effects.CheckConjure("Boneyard Aberration", effects.Conjure{Names: []string{skeleton, skeleton, skeleton}, Zone: game.ZoneGraveyard}).Apply(ctx)
})
