package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// random_catalog_card.go — the catalog side of S82 GAP7 seam S7-17 (#6479):
// "conjure a random creature card with mana value X onto the battlefield",
// "conjure a random artifact card with that mana value". The engine half is
// game/random_catalog_card.go: the card is drawn from the C2 catalog (the
// owner's answer to Q2, as for Discord, Lord of Disharmony) by a data filter,
// from the keyed pick stream, and lands through conjure's own doors.

// ConjureRandomCard is "conjure a random <Filter> card into <Zone>" for the
// item's controller.
type ConjureRandomCard struct {
	// Filter is the card's quality ("a creature card", "an artifact card").
	Filter game.CatalogCardFilter
	// ManaValueIsX adds "with mana value X", X being the spell's own X.
	ManaValueIsX bool
	// Zone is where the card goes: game.ZoneHand, game.ZoneLibrary,
	// game.ZoneGraveyard or game.ZoneBattlefield.
	Zone game.ZoneKind
	// Tapped enters a battlefield conjure tapped.
	Tapped bool
}

func (c ConjureRandomCard) Apply(ctx *Context) error {
	f := c.Filter
	if c.ManaValueIsX {
		f.ManaValue, f.HasManaValue = ctx.X(), true
	}
	_, err := ConjureRandomCardFor(ctx, ctx.Controller(), c.Zone, c.Tapped, f)
	return err
}

// ConjureRandomCardFor conjures one random catalog card per filter for `who`
// into `zone`, attributed to the item's source, the cards landing together.
// It answers the IDs of the cards that landed (none for a filter no catalog
// card matches).
func ConjureRandomCardFor(ctx *Context, who uuid.UUID, zone game.ZoneKind, tapped bool, filters ...game.CatalogCardFilter) ([]uuid.UUID, error) {
	return ctx.Game.ConjureRandomCatalogCardForEffect(game.ConjureSpec{
		Player: who,
		Source: ctx.Source(),
		Zone:   zone,
		Tapped: tapped,
	}, filters...)
}

// RandomCreatureWithManaValue is the quality "a creature card with mana value
// mv".
func RandomCreatureWithManaValue(mv int) game.CatalogCardFilter {
	return game.CatalogCardFilter{CardType: "creature", ManaValue: mv, HasManaValue: true}
}

// CondXBetween is "if X is <Min>" / "if X is <Min> or more" on a spell: the
// spell's X as it resolves is at least Min and, when Max is above zero, at
// most Max.
type CondXBetween struct{ Min, Max int }

func (c CondXBetween) Holds(ctx *Context) bool {
	x := ctx.X()
	return x >= c.Min && (c.Max <= 0 || x <= c.Max)
}

func (CondXBetween) Condition() (game.FootprintStep, bool) { return game.FootprintStep{}, false }

// RandomLibraryCards picks up to n distinct cards of player's library that
// match, at random, from the effect's keyed pick stream ("a random creature
// card from your library"). It moves nothing. Nil when none matches.
func RandomLibraryCards(ctx *Context, player uuid.UUID, match func(game.Card) bool, n int) []uuid.UUID {
	if n <= 0 {
		return nil
	}
	ids := SeekCandidates(ctx.Game, player, match)
	if len(ids) == 0 {
		return nil
	}
	return ctx.Game.ChooseAtRandomForEffect(RandomDraw(ctx), ids, n)
}

// RandomHandCard picks one card of player's hand that matches, at random,
// from the effect's keyed pick stream ("a random nonland card in your hand").
// uuid.Nil when none matches.
func RandomHandCard(ctx *Context, player uuid.UUID, match func(game.Card) bool) uuid.UUID {
	p := ctx.Game.PlayerByIDForEffect(player)
	if p == nil || p.Hand == nil {
		return uuid.Nil
	}
	var ids []uuid.UUID
	for _, c := range p.Hand.Cards {
		if match == nil || match(c) {
			ids = append(ids, c.InstanceID)
		}
	}
	if len(ids) == 0 {
		return uuid.Nil
	}
	return ctx.Game.ChooseAtRandomForEffect(RandomDraw(ctx), ids, 1)[0]
}
