package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sliver Queen Avatar — Vanguard (MTGO Vanguard, hand +0, life +7):
//
//	"Whenever you cast a non-Sliver creature spell, exile that spell. If you
//	 do, create a token that's a copy of a random non-Shapeshifter Sliver
//	 creature card with the same mana value as that spell."
//
// A trigger of a vanguard, working from its owner's command zone (CR 902.7,
// ADR 0232), for each non-Sliver creature spell its owner casts (a changeling
// is a Sliver). As it resolves the spell's mana value is read (CR 202.3, an X
// counted as chosen) and the spell is exiled from the stack; "if you do" is the
// spell reaching exile, so a spell countered or resolved in response gives no
// token. The creature card is drawn at random from the C2 catalog (the owner's
// answer to Q2: every card the engine implements, S7-17), a Sliver that is not
// a Shapeshifter with exactly that mana value, from the keyed pick stream, and
// the token copies its copiable values (CR 707.2). A mana value no such Sliver
// has makes none. No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fa019b10-ccbd-45d5-9dcf-b2cf5cdee928",
		Name:         "Sliver Queen Avatar",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast,
				effects.YouCast(effects.And(effects.Creature(), effects.Not(effects.Subtype("Sliver")))),
				"Sliver Queen Avatar — exile that spell; if you do, create a token that's a copy of a random non-Shapeshifter Sliver creature card with the same mana value",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil {
						return nil
					}
					ctx := effects.NewContext(g, item)
					return g.ExileSpellKeyedForEffect(item.Trigger.Event.CardID,
						effects.WithN(ctx.ItemTail(sliverQueenAvatarExiled), effects.TriggeringSpellManaValue(g, item)))
				}),
		},
	})
}

// sliverQueenAvatarExiled is "if you do, create a token that's a copy of a
// random …": the spell's mana value rides the tail as N, and the tail runs
// with the spell's ID only when it reached exile. An on-disk key.
var sliverQueenAvatarExiled = effects.CardTail("sliver-queen-avatar/exiled", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	card, ok := ctx.Game.RandomCatalogCardForEffect(effects.RandomDraw(ctx), game.CatalogCardFilter{
		CardType: "creature", Subtype: "Sliver", NotSubtype: "Shapeshifter",
		ManaValue: o.Tail.N, HasManaValue: true,
	})
	if !ok {
		return nil
	}
	return effects.CreateTokenCopies(ctx, ctx.Controller(), effects.TokenCopyTemplateFromCard(card), 1)
})
