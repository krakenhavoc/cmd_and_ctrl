package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lurker in the Deep — Enchantment Creature — Fish Illusion {3}{U}{U}{U},
// 7/7 (Alchemy: Duskmourn):
//
//	"Impending 3—{2}{U}{U}
//	 Whenever Lurker in the Deep enters or attacks, seek a nonland card.
//	 Whenever you seek one or more cards during your turn, conjure a
//	 duplicate of each of those cards into your hand, then manifest those
//	 duplicates."
//
// Seek is an Arena keyword action (seek.go); the seek event names the cards
// found (NoteSeekCards, S9-14), so "those cards" are exactly what that seek
// found, wherever they are now. The duplicates are conjured into the hand
// (CR 400.7 new objects), then manifested from the hand as one batch
// (CR 701.40a). "During your turn" is checked as the seek happens.
//
// No simplification.
func init() {
	effects.Register(effects.Impending(3, "{2}{U}{U}", effects.Spec{
		OracleID:     "b3e101ee-ad39-4776-9721-0afdce2c5d5d",
		Name:         "Lurker in the Deep",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 1},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEntersOrAttacks("Lurker in the Deep — seek a nonland card",
				effects.Do(effects.Seek{N: 1, Match: effects.SeekNonland})),
			effects.On(game.EventSeek, func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
				return effects.YouSought(ev, source, lki, g) && len(ev.CardIDs) > 0 && effects.IsYourTurn(g, source.Controller)
			}, "Lurker in the Deep — conjure a duplicate of each sought card into your hand, then manifest those duplicates",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil {
						return nil
					}
					ctx := effects.NewContext(g, item)
					_, err := effects.ConjureDuplicates(ctx, item.Controller, game.ZoneHand, ctx.ItemTail(lurkerInTheDeepManifest),
						item.Trigger.Event.CardIDs...)
					return err
				}),
		},
	}))
}

// lurkerInTheDeepManifest is "then manifest those duplicates": the cards the
// conjure landed in the hand, manifested together. An on-disk key: never
// renamed, never reused.
var lurkerInTheDeepManifest = effects.CardTail("lurker-in-the-deep/manifest", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	return ctx.Game.ManifestFromHandsKeyedForEffect(o.IDs, game.KeyedTail{})
})
