package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d058_helpers.go — shared rows for the Morningtide batch d058 (#5592).

// OldD058Kinship is the ability word kinship (CR 207.2c): "At the beginning of
// your upkeep, you may look at the top card of your library. If it shares a
// creature type with this creature, you may reveal it. If you do, <body>."
//
// The upkeep trigger is optional (the look), the type test reads this creature as
// it is (changeling included, game.SharesCreatureType), and the reveal is a second
// question; a card that is not shared, not revealed, or whose body does nothing
// stays on top, having only been looked at. key is the on-disk key of the reveal
// answer: never renamed, never reused.
func OldD058Kinship(name, key string, body func(ctx *Context) error) game.TriggeredAbility {
	reveal := MayYes(key, func(ctx *Context, r game.ConfirmAnswer) error {
		g, you, id := ctx.Game, ctx.Controller(), CarryAt(r, 0)
		p := g.PlayerByIDForEffect(you)
		if p == nil || p.Library == nil || len(p.Library.Cards) == 0 || p.Library.Cards[len(p.Library.Cards)-1].InstanceID != id {
			return nil
		}
		g.RevealTopOfLibraryForEffect(you, ctx.Source(), 1, name+" — kinship reveal")
		return body(ctx)
	})
	return Optional(AtYourUpkeep(name+" — kinship: look at the top card of your library; if it shares a creature type with this creature, you may reveal it",
		func(g *game.Game, item *game.StackItem) error {
			ctx := NewContext(g, item)
			looked := g.LookAtTopOfLibraryForEffect(item.Controller, 1)
			if len(looked) == 0 {
				return nil
			}
			creature, ok1 := g.LookupCardForEffect(item.SourceCardID)
			top, ok2 := g.LookupCardForEffect(looked[0])
			if !ok1 || !ok2 || !game.SharesCreatureType(&creature, &top) {
				return nil
			}
			return MayChoice{
				Player:   item.Controller,
				Question: name + " — reveal the top card of your library?",
				YesLabel: "Reveal it",
				NoLabel:  "Leave it on top",
				Then:     reveal,
				Carry:    []uuid.UUID{looked[0]},
			}.Apply(ctx)
		}), name+" — look at the top card of your library?")
}
