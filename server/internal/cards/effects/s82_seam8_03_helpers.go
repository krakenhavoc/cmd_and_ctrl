package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam8_03_helpers.go — the catalog side of S82 GAP8 seam S8-03 (#6479),
// "a copy of a card by name". The engine half is game/catalog_card_copy.go:
// the copy's characteristics come from the C2 catalog (CR 707.13, the owner's
// Q2 a), so the card copied needs no conjurable record, and a copy of a card
// that is not in the game is made outside it and offered for a cast while the
// effect resolves (CR 707.12, CR 608.2g). The token copy of a named catalog
// card (CreateTokenCopyOfRandomOneOf, GAP7 f275) and the duration copy
// (BecomeCopy) are the existing doors; these helpers feed them a catalog
// template.

// CatalogTemplates are the printed templates of the catalog cards with these
// oracle IDs, in order, skipping any the catalog lacks (none with no pool).
func CatalogTemplates(oracleIDs ...string) []game.Card {
	var out []game.Card
	for _, id := range oracleIDs {
		if t, ok := game.CatalogTemplateForEffect(id); ok {
			out = append(out, t)
		}
	}
	return out
}

// RandomOneOfCatalog chooses one of `oracleIDs` at random from the effect's
// keyed pick stream ("choose a card at random from among …", ADR 0054: an
// undo or a restore replays it) and answers its catalog template. False with
// no pool, no list, or a pick the catalog lacks.
func RandomOneOfCatalog(ctx *Context, oracleIDs []string) (game.Card, bool) {
	if game.CatalogCardPool == nil || len(oracleIDs) == 0 {
		return game.Card{}, false
	}
	ids := make([]uuid.UUID, 0, len(oracleIDs))
	for _, o := range oracleIDs {
		ids = append(ids, uuid.MustParse(o))
	}
	pick := ctx.Game.ChooseAtRandomForEffect(RandomDraw(ctx), ids, 1)[0]
	return game.CatalogTemplateForEffect(pick.String())
}

// CopyCatalogCardsAndOfferCast creates a copy of each template outside the
// game for ctx's controller (CR 707.13) and offers its cast during the
// resolution (CR 707.12): free is "without paying its mana cost"; maxCasts
// > 0 is "cast up to N of the copies", zero offers each one. The copies not
// cast cease to exist (CR 707.10a). It answers the copies' IDs.
func CopyCatalogCardsAndOfferCast(ctx *Context, templates []game.Card, free bool, maxCasts int) []uuid.UUID {
	offer := game.CardCopyOffer{
		Player:           ctx.Controller(),
		Source:           ctx.Source(),
		Timing:           game.TimingFlash,
		MaxCasts:         maxCasts,
		DuringResolution: true,
	}
	if src, ok := ctx.Game.LookupCardForEffect(ctx.Source()); ok {
		offer.SourceName = src.Name
	}
	if free {
		offer.Cost = "{0}"
	}
	return ctx.Game.CopyCatalogCardsAndOfferCastForEffect(offer, templates)
}

// CopyRandomOneOfAndMayCastFree is "choose a card at random from among <list>.
// Create a copy of that card. You may cast the copy without paying its mana
// cost" (Mysterious Confluence, Really Charming Prince, Happy Yargle Day!).
// Nothing happens with no pool.
func CopyRandomOneOfAndMayCastFree(ctx *Context, oracleIDs []string) error {
	t, ok := RandomOneOfCatalog(ctx, oracleIDs)
	if !ok {
		return nil
	}
	CopyCatalogCardsAndOfferCast(ctx, []game.Card{t}, true, 0)
	return nil
}

// CatalogCopyValues are the copiable values a permanent that becomes a copy
// of the catalog card `oracleID` takes (CR 707.2, single-faced as CR 707.8
// makes a copy), for BecomeCopy.Values. False when the catalog lacks it.
func CatalogCopyValues(oracleID string) (game.PrintedValues, bool) {
	t, ok := game.CatalogTemplateForEffect(oracleID)
	if !ok {
		return game.PrintedValues{}, false
	}
	return game.SingleFacedCopiableValuesOf(t), true
}

// CreateLinkedTokenCopyOfRandomOneOf is CreateTokenCopyOfRandomOneOf with the
// token linked to the source object that made it (game.Card.CreatedWith,
// CR 607.1d), for "sacrifice each token created with it" (Form of the Stax
// Player).
func CreateLinkedTokenCopyOfRandomOneOf(ctx *Context, oracleIDs []string) error {
	t, ok := RandomOneOfCatalog(ctx, oracleIDs)
	if !ok {
		return nil
	}
	ref, ok := ctx.SourceRef()
	if !ok {
		return nil
	}
	return ctx.Game.CreateTokensKeyedForEffect(game.TokenCreation{
		Controller: ctx.Controller(),
		Source:     ctx.Source(),
		Groups: []game.TokenGroup{{
			Template:    CopiedToken(TokenCopyTemplateFromCard(t)),
			Count:       1,
			CreatedWith: game.PermissionCardRef(ref),
		}},
	}, game.KeyedTail{})
}

// SacrificeTokensCreatedWithSource is "sacrifice each token created with
// <this object>": every token linked to the item's source object
// (CreatedWith) that the item's controller controls, since a player
// sacrifices only their own permanents (CR 701.21a). The leaves trigger
// names the object that left.
func SacrificeTokensCreatedWithSource(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	ref, ok := ctx.SourceRef()
	if !ok {
		return nil
	}
	var mine []uuid.UUID
	for _, id := range g.TokensCreatedWithForEffect(game.PermissionCardRef(ref)) {
		if c, ok := g.LookupCardForEffect(id); ok && c.Controller == item.Controller {
			mine = append(mine, id)
		}
	}
	if len(mine) == 0 {
		return nil
	}
	return g.SacrificeAllKeyedForEffect(item.SourceCardID, mine, game.KeyedTail{})
}

// ChooseCatalogCardName asks ctx's controller, as the effect resolves, to
// choose a card name among the catalog cards with the filter's quality ("choose
// a creature card name with an identical mana cost", Killer Cosplay), and
// hands the chosen name to `then` as its Word. The vocabulary is closed: the
// card named is then copied, so it must be a catalog card (the owner's Q2 a).
// False, with nothing queued and `then` not run, when no catalog card matches.
func ChooseCatalogCardName(ctx *Context, f game.CatalogCardFilter, reason string, then game.KeyedTail) bool {
	names := game.CatalogCardNamesForEffect(f)
	return ctx.Game.QueueCatalogCardNameChoiceKeyedForEffect(ctx.Controller(), ctx.Source(), reason, names, then) != uuid.Nil
}

// CatalogTemplateNamed is the printed template of the catalog card with the
// chosen name and the filter's quality ("the card with the chosen name"), or
// false.
func CatalogTemplateNamed(name string, f game.CatalogCardFilter) (game.Card, bool) {
	return game.CatalogTemplateNamedForEffect(name, f)
}

// CreateTokenCopyOfTemplateExiledAtNextEndStep creates, for `controller`, one
// token that's a copy of the catalog template `tmpl` (CR 707.2), with
// `except` applied to its values (TokenCopyGainsHaste is "that token gains
// haste"), and exiles it at the beginning of the next end step: Mimic Vat's
// shape (TrekB40CreateCopyExiledAtNextEndStep) for a card that is not in the
// game (Gallery of Legends).
func CreateTokenCopyOfTemplateExiledAtNextEndStep(ctx *Context, controller uuid.UUID, tmpl game.Card, except func(*game.Card), label string) error {
	tok := TokenCopyTemplateFromCard(tmpl)
	if except != nil {
		except(&tok)
	}
	made, err := ctx.Game.CreateTokensForEffect(controller, CopiedToken(tok), 1, game.TokenEntryOptions{})
	if err != nil || len(made) == 0 {
		return err
	}
	return ScheduleDelayedTrigger{
		At:         game.StepEnd,
		Controller: controller,
		Label:      label,
		Cards:      made,
		Body:       ExileListedCardsBody,
	}.Apply(ctx)
}
