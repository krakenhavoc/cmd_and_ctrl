package cardslu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mayael the Anima Avatar — Vanguard (MTGO Vanguard, hand +1, life +5):
//
//	"At the beginning of your upkeep, reveal the top card of your library.
//	 If it's a creature card with power 5 or greater, put it into your
//	 hand. Otherwise, you may put it on the bottom of your library."
//
// A triggered ability of a vanguard (CR 902.7, ADR 0232). The card is
// revealed, then put into hand if it is a creature card with power 5 or
// greater (not a draw), and otherwise left on top unless its owner says to
// put it on the bottom. No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9d16007e-c119-43f9-bdb8-4ea3adf7b135",
		Name:         "Mayael the Anima Avatar",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Mayael the Anima Avatar — reveal the top card of your library; if it's a creature card with power 5 or greater, put it into your hand, otherwise you may put it on the bottom",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					player := item.Controller
					const label = "Mayael the Anima Avatar — reveal the top card of your library"
					ids := g.RevealTopOfLibraryForEffect(player, ctx.Source(), 1, label)
					if len(ids) == 0 {
						return nil
					}
					big := func(g *game.Game, _ uuid.UUID, c game.Card) bool {
						return c.IsCreature() && g.PowerAnywhereForEffect(c) >= 5
					}
					if c, ok := g.LookupCardForEffect(ids[0]); ok && big(g, player, c) {
						return effects.TakeFromLibraryToHand{
							Player: player,
							Cards:  ids,
							Match:  big,
							All:    true,
							Label:  label + " — put it into your hand",
							Key:    effects.TakeRestBottomAny,
						}.Apply(ctx)
					}
					return effects.MayChoice{
						Question: "Mayael the Anima Avatar — put the revealed card on the bottom of your library?",
						Then:     mayaelAvatarBottom,
						Carry:    ids,
					}.Apply(ctx)
				}),
		},
	})
}

// mayaelAvatarBottom is the yes branch: the revealed card goes to the
// bottom of its owner's library if it is still on top of nothing else
// (still in that library). An on-disk key: never renamed, never reused.
var mayaelAvatarBottom = effects.MayYes("confirm/s82-f229-mayael-avatar-bottom", func(ctx *effects.Context, r game.ConfirmAnswer) error {
	id := effects.CarryAt(r, 0)
	if id == uuid.Nil {
		return nil
	}
	return ctx.Game.PutOnBottomInRandomOrderForEffect(ctx.Controller(), game.ZoneLibrary, []uuid.UUID{id})
})
