package cardsd

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Darigaaz's Whelp — Creature — Dragon {1}{B}, 2/1 (Alchemy: Dominaria
// United, S82 GAP7 f119, #6479):
//
//	"Kicker {1}{R}
//	 Flying
//	 Whenever you draw a Dragon card, it perpetually gets +1/+1.
//	 When Darigaaz's Whelp enters, if it was kicked, seek a Dragon card.
//	 Darigaaz's Whelp and that Dragon card each perpetually get +1/+1."
//
// The draw trigger changes the card just drawn, in your hand (S7-04). The
// enters trigger is an intervening "if" (CR 603.4) on the kicker; its seek is
// the engine's (S7-03) and the +1/+1 goes to the sought card too, only if one
// was found.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "84aefd30-87fd-4b33-8192-5eb8bc0ada08",
		Name:            "Darigaaz's Whelp",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		OptionalCosts:   []game.AdditionalCost{effects.Kicker("{1}{R}")},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventDrawCard, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if !effects.ByYou(ev, source, game.Characteristic{}, g) {
					return false
				}
				c, ok := g.LookupCardForEffect(ev.CardID)
				return ok && c.HasSubtype(source.TextSubtype("Dragon"))
			}, "Darigaaz's Whelp — the Dragon card you drew perpetually gets +1/+1", func(g *game.Game, item *game.StackItem) error {
				if item.Trigger == nil || item.Trigger.Event.CardID == uuid.Nil {
					return nil
				}
				return effects.PerpetuallyModifyCard(effects.NewContext(g, item), item.Trigger.Event.CardID, game.ModifyPTMod(1, 1))
			}),
			effects.On(game.EventETB, effects.AllOf(effects.Self, effects.ThisKickedAtLeast(1)),
				"Darigaaz's Whelp — seek a Dragon card; it and Darigaaz's Whelp each perpetually get +1/+1", func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					ids := effects.SeekPick(ctx, item.Controller, func(c game.Card) bool { return c.HasSubtype(ctx.TextSubtype("Dragon")) }, 1)
					if len(ids) > 0 {
						if err := g.TakeFromLibraryToHandKeyedForEffect(item.Controller, ids, game.KeyedTail{}); err != nil {
							return err
						}
						if err := effects.PerpetuallyModifyCard(ctx, ids[0], game.ModifyPTMod(1, 1)); err != nil {
							return err
						}
					}
					// The Whelp changes even when no Dragon was found.
					return effects.PerpetuallyModifyCard(ctx, item.SourceCardID, game.ModifyPTMod(1, 1))
				}),
		},
	})
}
