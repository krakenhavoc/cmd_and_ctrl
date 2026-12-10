package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f203_helpers.go — GAP7 batch f203 (#6479).

// RandomGreatestManaValueCreatureInHand picks, at random from the keyed pick
// stream, one of the creature cards in `player`'s hand that have the greatest
// mana value among the creature cards there ("a random creature card with the
// greatest mana value among creature cards in your hand"). uuid.Nil when the
// hand holds no creature card. A card whose mana value the engine cannot read
// counts as 0.
func RandomGreatestManaValueCreatureInHand(ctx *Context, player uuid.UUID) uuid.UUID {
	p := ctx.Game.PlayerByIDForEffect(player)
	if p == nil || p.Hand == nil {
		return uuid.Nil
	}
	best := -1
	var ids []uuid.UUID
	for _, c := range p.Hand.Cards {
		if !c.IsCreature() {
			continue
		}
		mv, _ := c.ParsedManaValue()
		switch {
		case mv > best:
			best, ids = mv, []uuid.UUID{c.InstanceID}
		case mv == best:
			ids = append(ids, c.InstanceID)
		}
	}
	if len(ids) == 0 {
		return uuid.Nil
	}
	return ctx.Game.ChooseAtRandomForEffect(RandomDraw(ctx), ids, 1)[0]
}

// RevealRandomNonlandFromHand reveals, to the whole table, a nonland card of
// `player`'s hand chosen at random from the keyed pick stream ("target opponent
// reveals a nonland card at random from their hand") and answers its ID, or
// uuid.Nil when the hand holds none.
func RevealRandomNonlandFromHand(ctx *Context, player uuid.UUID) uuid.UUID {
	id := RandomHandCard(ctx, player, func(c game.Card) bool { return !c.IsLand() })
	if id == uuid.Nil {
		return uuid.Nil
	}
	ctx.Game.RevealForEffect(game.RevealSpec{Player: player, Source: ctx.Source(), Reason: "revealed at random", Cards: []uuid.UUID{id}})
	return id
}

// RandomLandInLibraryToGraveyard is "put a random land card from your library
// into your graveyard": a plain zone change, not a mill (CR 400.3).
func RandomLandInLibraryToGraveyard(ctx *Context, player uuid.UUID) error {
	ids := RandomLibraryCards(ctx, player, func(c game.Card) bool { return c.IsLand() }, 1)
	if len(ids) == 0 {
		return nil
	}
	return ctx.Game.PutFromLibraryIntoGraveyardForEffect(player, ids[0])
}

// CreateTokenCopyOfRandomCatalogCard is "create a token that's a copy of a
// random <quality> card": the card is drawn from the C2 catalog (S7-17) and the
// token takes its printed values (CR 707.2). With no pool or no matching card
// nothing is created.
func CreateTokenCopyOfRandomCatalogCard(ctx *Context, f game.CatalogCardFilter) error {
	tmpl, ok := ctx.Game.RandomCatalogCardForEffect(RandomDraw(ctx), f)
	if !ok {
		return nil
	}
	return CreateTokenCopies(ctx, ctx.Controller(), TokenCopyTemplateFromCard(tmpl), 1)
}

// OtherCreaturesYouControlToExile is the offer of "exile another creature you
// control" as the effect resolves (Yannik, Scavenging Sentinel; Fear of
// Change): every creature `of` controls except `src`, less those a trigger may
// not exile (#6099), one to pick; nothing on offer skips the choice. For
// ChoosePermanents.Candidates.
func OtherCreaturesYouControlToExile(src uuid.UUID) func(g *game.Game, of uuid.UUID) ([]uuid.UUID, int, int) {
	return func(g *game.Game, of uuid.UUID) ([]uuid.UUID, int, int) {
		ids := PermanentsControlledByMatching(g, of, And(Creature(), NotSelf(src)))
		ids = ExileableByTrigger(g, ids)
		if len(ids) == 0 {
			return nil, 0, 0
		}
		return ids, 1, 1
	}
}
