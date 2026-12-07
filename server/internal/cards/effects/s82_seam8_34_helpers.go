package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam8_34_helpers.go — the catalog side of S82 GAP8 seam S8-34
// (#6479; owner answer Q16 of s82/GAP8PLAN.md): the digital-only
// definitions that are not in Scryfall or the Comprehensive Rules,
// transcribed with their sources in s82/data/q16_digital_definitions.json.
//
//	GainPrismatic(ctx, ids...)            "<it> perpetually gains prismatic"
//	ThenPerpetuallyGainsPrismatic         the same, as a conjure's keyed tail
//	ConjureDuplicatesWithPrismatic(…)     "conjure a duplicate of <it> into
//	                                      your hand. It perpetually gains
//	                                      prismatic."
//
// Prismatic itself is game.KeywordPrismatic (game/prismatic.go): "Mana of
// any type can be spent to cast prismatic spells", always granted
// perpetually, read by the one cast pricer.

// GainPrismatic is "<each of ids> perpetually gains prismatic". A card
// that is gone gains nothing.
func GainPrismatic(ctx *Context, ids ...uuid.UUID) error {
	for _, id := range ids {
		if id == uuid.Nil {
			continue
		}
		if err := ctx.Game.GainKeywordPerpetuallyForEffect(id, game.KeywordPrismatic); err != nil {
			return err
		}
	}
	return nil
}

// ThenPerpetuallyGainsPrismatic is the keyed tail of a conjure whose text
// goes on "It perpetually gains prismatic" / "The duplicates perpetually
// gain prismatic": every card that landed gains it. An on-disk key.
var ThenPerpetuallyGainsPrismatic = CardTail("s82-seam8-34/then-perpetually-gains-prismatic", func(ctx *Context, o game.TailOutcome) error {
	return GainPrismatic(ctx, o.IDs...)
})

// ConjureDuplicatesWithPrismatic is "<who> conjures a duplicate of <each
// of `of`> into <zone>. It perpetually gains prismatic." It returns the
// IDs that landed by the time it returned.
func ConjureDuplicatesWithPrismatic(ctx *Context, who uuid.UUID, zone game.ZoneKind, of ...uuid.UUID) ([]uuid.UUID, error) {
	return ConjureDuplicates(ctx, who, zone, ctx.Tail(ThenPerpetuallyGainsPrismatic), of...)
}

// ConjureDuplicatesOfCardsWithPrismatic is ConjureDuplicatesWithPrismatic
// from the objects' last-known values (CR 608.2h), for an object that has
// left the zone the instruction names.
func ConjureDuplicatesOfCardsWithPrismatic(ctx *Context, who uuid.UUID, zone game.ZoneKind, of ...game.Card) ([]uuid.UUID, error) {
	return ctx.Game.ConjureDuplicateOfCardsForEffect(game.ConjureSpec{
		Player: who,
		Source: ctx.Source(),
		Zone:   zone,
		Then:   ctx.Tail(ThenPerpetuallyGainsPrismatic),
	}, of...)
}

// ConjureRandomFromAnOpponentsLibraryWithPrismatic is "conjure a duplicate
// of a random <Match> card from an opponent's library into your hand. It
// perpetually gains prismatic." (Clone Crafter, Lae'zel, Illithid Thrall).
// "An opponent" is not a target: the controller chooses one as the effect
// resolves (Baleful Mastery's reading), then one card of that library that
// Match admits is picked on the effect's keyed random stream. A library
// with no such card conjures nothing. Match nil is any card.
type ConjureRandomFromAnOpponentsLibraryWithPrismatic struct {
	Question string
	// Creature narrows the pick to creature cards.
	Creature bool
}

func (c ConjureRandomFromAnOpponentsLibraryWithPrismatic) Apply(ctx *Context) error {
	then := randomCardFromChosenOpponentsLibrary
	if c.Creature {
		then = randomCreatureFromChosenOpponentsLibrary
	}
	return ChoosePlayer{Among: Opponents, Question: c.Question, ThenKey: then}.Apply(ctx)
}

// conjureRandomLibraryDuplicateWithPrismatic is the rest of it, once the
// library's owner is known: one random card of `owner`'s library that
// match admits, duplicated into the controller's hand with prismatic.
func conjureRandomLibraryDuplicateWithPrismatic(ctx *Context, owner uuid.UUID, match func(game.Card) bool) error {
	if owner == uuid.Nil {
		return nil
	}
	ids := RandomLibraryCards(ctx, owner, match, 1)
	if len(ids) == 0 {
		return nil
	}
	_, err := ConjureDuplicatesWithPrismatic(ctx, ctx.Controller(), game.ZoneHand, ids...)
	return err
}

// The chosen-opponent continuations. On-disk keys.
var (
	randomCreatureFromChosenOpponentsLibrary = ChoosePlayerThen("option-pick/s82-seam8-34-random-creature-from-an-opponents-library", func(ctx *Context, p uuid.UUID, _ []uuid.UUID) error {
		return conjureRandomLibraryDuplicateWithPrismatic(ctx, p, func(c game.Card) bool { return c.IsCreature() })
	})
	randomCardFromChosenOpponentsLibrary = ChoosePlayerThen("option-pick/s82-seam8-34-random-card-from-an-opponents-library", func(ctx *Context, p uuid.UUID, _ []uuid.UUID) error {
		return conjureRandomLibraryDuplicateWithPrismatic(ctx, p, nil)
	})
)

// ConjureRandomFromLibraryWithPrismatic is the same for a library whose
// owner the card already names ("a random card from their library",
// Undercity Plunder): no choice is asked.
func ConjureRandomFromLibraryWithPrismatic(ctx *Context, owner uuid.UUID, match func(game.Card) bool) error {
	return conjureRandomLibraryDuplicateWithPrismatic(ctx, owner, match)
}

// ThenDuplicateTheCarriedCardWithPrismatic is the keyed tail of a move whose
// text goes on "conjure a duplicate of that card into your hand. It
// perpetually gains prismatic." (Vesuvan Mist, Warzone Duplicator): the
// card the tail carries is duplicated into the controller's hand wherever
// the move left it. A token has ceased to exist and duplicates nothing
// (S7-13). An on-disk key.
var ThenDuplicateTheCarriedCardWithPrismatic = CardTail("s82-seam8-34/then-duplicate-the-carried-card-with-prismatic", func(ctx *Context, o game.TailOutcome) error {
	if len(o.Tail.Carry) == 0 {
		return nil
	}
	_, err := ConjureDuplicatesWithPrismatic(ctx, ctx.Controller(), game.ZoneHand, o.Tail.Carry[0])
	return err
})

// MayDiscardToDuplicateWithPrismatic is "you may discard a card. If you do,
// conjure a duplicate of <of> into your hand. It perpetually gains
// prismatic." for the resolving item's controller (Soul Servitude, Vona de
// Iedo): a keyed "up to one" discard whose continuation duplicates `of`
// (S7-13) with prismatic when a card was discarded. An empty hand discards
// nothing and conjures nothing.
func MayDiscardToDuplicateWithPrismatic(ctx *Context, of uuid.UUID, question string) error {
	return ctx.Game.PlayerDiscardsThenKeyedForEffect(game.DiscardPrompt{
		Player: ctx.Controller(), Source: ctx.Source(), N: 1, UpTo: true,
		Question: question,
		Asked:    game.NewAskedItem(ctx.Item),
	}, discardedToDuplicateWithPrismatic, []uuid.UUID{of})
}

// discardedToDuplicateWithPrismatic is MayDiscardToDuplicateWithPrismatic's
// "If you do". An on-disk key.
var discardedToDuplicateWithPrismatic = game.RegisterDiscardThen("choose-cards/s82-seam8-34-discarded-to-duplicate-with-prismatic", func(g *game.Game, r game.DiscardsDone) error {
	if r.Discarded.Count() == 0 || r.Item == nil || len(r.Carry) == 0 {
		return nil
	}
	ctx := NewContext(g, r.Item)
	_, err := ConjureDuplicatesWithPrismatic(ctx, ctx.Controller(), game.ZoneHand, r.Carry[0])
	return err
})
