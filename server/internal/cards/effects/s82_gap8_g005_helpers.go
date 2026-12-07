package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap8_g005_helpers.go — S82 GAP8 batch g005 (#6479): the shared
// vocabulary of the cards of seam S8-01 (perpetual kinds II: a cost change on
// a set of cards, incorporate, a set mana cost, the loss of one own ability).

// Gap8HandCardsPerpetuallyCostLess is "<cards> in your hand perpetually gain
// 'This spell costs {n} less to cast.'": every card of `player`'s hand that
// matches as the instruction resolves (a nil match is every card).
func Gap8HandCardsPerpetuallyCostLess(ctx *Context, player uuid.UUID, match func(c game.Card) bool, n int) error {
	return Gap7F122PerpetuallyEach(ctx, Gap7F122HandCards(ctx.Game, player, match), game.PerpetualCostLessMod(n))
}

// Gap8SpellColorCount is the number of colours a spell has as it is now
// (CR 105.2), its perpetual changes included: an incorporated {G} on a blue
// card makes it two. Zero for a spell that cannot be found.
func Gap8SpellColorCount(g *game.Game, spellID uuid.UUID) int {
	c, ok := g.LookupCardForEffect(spellID)
	if !ok {
		return 0
	}
	return len(c.EffectiveColors())
}

// Gap8WheneverYouCastAMulticoloredSpell is "Whenever you cast a multicolored
// spell, <effect>", with the spell's colour count read as the trigger is put
// on the stack into item.Params.Amount, so a spell countered in response still
// counts as it was (CR 608.2h).
func Gap8WheneverYouCastAMulticoloredSpell(label string, effect Effect) game.TriggeredAbility {
	return game.TriggeredAbility{
		Watches: []game.EventKind{game.EventCast},
		Key:     label,
		AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
			return source != nil && ev.Actor == source.Controller && B25CastIsMulticolored(ev, g)
		},
		Build: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
			item := game.NewTriggeredItem(source, label)
			item.Params.Amount = Gap8SpellColorCount(g, ev.CardID)
			return item
		},
		Effect: effect,
	}
}

// Gap8IncorporateAndGrant is `apply` for "that card perpetually incorporates
// <cost> and gains '<ability>'": the cost change and the grant of the bundle
// `grantKey` share one timestamp.
func Gap8IncorporateAndGrant(sourceName, cost, grantKey string) func(g *game.Game, id uuid.UUID) error {
	return Gap7PerpetualMods(sourceName, game.IncorporateMod(cost), game.GrantAbilitiesMod(grantKey))
}

// Gap8EachOpponentWhoCouldntDiscards is an edict's continuation for "Each
// opponent who can't discards a card": an opponent the edict never asked had
// nothing to sacrifice, and discards a card of their choice (CR 701.9a).
func Gap8EachOpponentWhoCouldntDiscards(question string) func(ctx *Context, sacrificed game.PromptedSacrifices) error {
	return func(ctx *Context, sacrificed game.PromptedSacrifices) error {
		var cant []uuid.UUID
		for _, opp := range ctx.Opponents() {
			if !sacrificed.Sacrificed(opp) {
				cant = append(cant, opp)
			}
		}
		if len(cant) == 0 {
			return nil
		}
		ctx.Game.PlayersDiscardForEffect(cant, game.DiscardPrompt{Source: ctx.Source(), N: 1, Question: question})
		return nil
	}
}

// Gap8DrainItemAmount is "for each <thing counted as the trigger was put on
// the stack>, each opponent loses 1 life and you gain 1 life": a drain of
// item.Params.Amount, the count the row's Build froze (Lurking Spinecrawler's
// "for each of that spell's colors"). Its footprint is the drain's, with the
// loss read off the item (game.FootprintStep.AmountFromItem).
type Gap8DrainItemAmount struct{}

func (Gap8DrainItemAmount) Apply(ctx *Context) error {
	if ctx.Item == nil || ctx.Item.Params.Amount <= 0 {
		return nil
	}
	n := ctx.Item.Params.Amount
	if err := EachOpponentLosesLifeNow(ctx.Game, ctx.Item, n); err != nil {
		return err
	}
	return GainLife{Amount: n}.Apply(ctx)
}

func (Gap8DrainItemAmount) footprints() ([]game.FootprintStep, bool) {
	return []game.FootprintStep{
		{Kind: game.FootprintLoseLifeEachOpponent, AmountFromItem: true},
		{Kind: game.FootprintGainLife},
	}, true
}
