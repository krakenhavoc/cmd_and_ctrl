package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Wheeling Runner — {3}{R} Legendary Creature — Splinter Gamer 3/4
// (Unknown Event, GAP8 batch g012, #6479):
//
//	"You may spend any type of mana to cast cards that didn't start in your
//	 deck.
//	 Whenever The Wheeling Runner deals combat damage to a player, you may
//	 discard your hand. If you do, choose four Vintage-legal cards at
//	 random. Add those cards to your hand.
//	 Ready to run (You can have two commanders if both have ready to run.)"
//
// The first ability is a "spend mana as though it were mana of any type"
// grant (CR 609.4b, Vizier of the Menagerie's AnyType) narrowed to casting a
// spell that did not start in its controller's deck: a conjured or
// otherwise created card, a copy, or a card another player owns (the same
// reading as ManaRestrictSpellNotFromStartingDeck). The trigger asks "you
// may" as it resolves; discarding a hand with no cards in it is not
// discarding (Amber Gristle O'Maul's reading). On a discard, four different
// catalog cards legal or restricted in Vintage are drawn on the keyed pick
// stream (the owner's Q2 a makes the C2 catalog the pool) and conjured into
// its controller's hand. Ready to run is the commander pairing the deck
// checker reads off the oracle text (deck/commander_variants.go).
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d4199531-b8b2-4c3d-b0a2-534f38d7f3bb",
		Name:         "The Wheeling Runner",
		Completeness: effects.CompletenessFull,
		AnyColorSpend: []game.AnyColorSpendStatic{{
			Label:   "You may spend any type of mana to cast cards that didn't start in your deck.",
			Whose:   game.AnyColorSpendYou,
			AnyType: true,
			Covers: func(ctx game.ManaSpendContext) bool {
				return ctx.Purpose == game.SpendPurposeCast &&
					(ctx.NotFromStartingDeckSpell || (ctx.SpellOwner != uuid.Nil && ctx.Payer != uuid.Nil && ctx.SpellOwner != ctx.Payer))
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisDealsCombatDamageToAPlayer("The Wheeling Runner — you may discard your hand; if you do, add four random Vintage-legal cards to your hand",
				func(g *game.Game, item *game.StackItem) error {
					return effects.MayChoice{
						Question: "The Wheeling Runner — discard your hand? If you do, add four random Vintage-legal cards to your hand.",
						Then:     theWheelingRunnerDiscard,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// theWheelingRunnerDiscard is the yes. An on-disk key: never renamed, never
// reused.
var theWheelingRunnerDiscard = effects.MayYes("confirm/the-wheeling-runner-discard-hand", func(ctx *effects.Context, r game.ConfirmAnswer) error {
	n, err := effects.DiscardWholeHand(ctx.Game, r.Chooser)
	if err != nil || n == 0 {
		return err
	}
	picked := ctx.Game.RandomCatalogCardsForEffect(effects.RandomDraw(ctx), game.CatalogCardFilter{LegalIn: effects.VintageLegal}, 4)
	_, err = ctx.Game.ConjureCatalogCardsForEffect(game.ConjureSpec{Player: r.Chooser, Source: ctx.Source(), Zone: game.ZoneHand}, picked)
	return err
})
