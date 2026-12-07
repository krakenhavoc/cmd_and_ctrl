package effects

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam8_03b_helpers.go — the cards of S82 GAP8 batches g011 and g012
// (#6479) on seam S8-03, "a copy of a card by name": token copies of catalog
// cards chosen at random by a quality, made tapped and attacking or attached
// to a creature, and the legality words the Un cards print.

// Legality words, read as Scryfall's legality keys (CatalogCardFilter.LegalIn:
// legal or restricted in at least one of them).
var (
	// TournamentLegal is "tournament-legal": legal in a format sanctioned
	// for paper tournaments (Standard, Pioneer, Modern, Legacy, Vintage,
	// Pauper).
	TournamentLegal = []string{"standard", "pioneer", "modern", "legacy", "vintage", "pauper"}
	// EternalLegal is "Eternal-legal": legal in an Eternal format (Legacy
	// or Vintage).
	EternalLegal = []string{"legacy", "vintage"}
	// VintageLegal is "Vintage-legal".
	VintageLegal = []string{"vintage"}
)

// RandomCatalogTemplate chooses one catalog card with the filter's quality at
// random, from the effect's keyed pick stream (an undo or a restore replays
// it), and answers its printed template. False with no pool or no match.
func RandomCatalogTemplate(ctx *Context, f game.CatalogCardFilter) (game.Card, bool) {
	return ctx.Game.RandomCatalogCardForEffect(RandomDraw(ctx), f)
}

// CreateTappedAttackingTokenCopyOf is "create a token that's a tapped and
// attacking copy of <catalog card>": its controller chooses which player,
// planeswalker or battle it attacks (CR 508.4), the one the triggering
// attacker attacks offered first; a single choice is not asked. It was never
// declared as an attacker, so no attack trigger fires for it (CR 508.4).
// With nothing it could attack it enters tapped and not attacking
// (CR 508.4a). Nothing when the catalog lacks the card.
func CreateTappedAttackingTokenCopyOf(ctx *Context, tmpl game.Card, label string) error {
	if tmpl.OracleID == "" {
		return nil
	}
	var ids []uuid.UUID
	for _, ref := range ctx.Game.AttackTargetsForEffect(ctx.Controller()) {
		ids = append(ids, ref.ID)
	}
	if i := slices.Index(ids, TriggerAttackTarget(ctx.Item)); i > 0 {
		ids = append([]uuid.UUID{ids[i]}, slices.Delete(ids, i, i+1)...)
	}
	switch len(ids) {
	case 0:
		return createTappedAttackingCatalogCopy(ctx, tmpl.OracleID, uuid.Nil)
	case 1:
		return createTappedAttackingCatalogCopy(ctx, tmpl.OracleID, ids[0])
	}
	options := make([]game.ChoiceOption, len(ids))
	for i, id := range ids {
		options[i] = game.ChoiceOption{Label: AttackTargetName(ctx.Game, id)}
	}
	return PickOption{
		Question: label + " — choose what the " + tmpl.Name + " token is attacking",
		Options:  options,
		ThenKey:  tappedAttackingCatalogCopyChosen,
		Carry:    ids,
		Words:    []string{tmpl.OracleID},
	}.Apply(ctx)
}

func createTappedAttackingCatalogCopy(ctx *Context, oracleID string, defender uuid.UUID) error {
	t, ok := game.CatalogTemplateForEffect(oracleID)
	if !ok {
		return nil
	}
	return ctx.Game.CreateTokensKeyedForEffect(game.TokenCreation{
		Controller: ctx.Controller(),
		Source:     ctx.Source(),
		Groups: []game.TokenGroup{{
			Template:  CopiedToken(TokenCopyTemplateFromCard(t)),
			Count:     1,
			Entry:     game.TokenEntryOptions{Tapped: true},
			Attacking: defender,
		}},
	}, game.KeyedTail{})
}

// tappedAttackingCatalogCopyChosen makes the token attacking the chosen
// defender. Nobody chose (the controller left): nothing happens. An on-disk
// key: never renamed, never reused.
var tappedAttackingCatalogCopyChosen = OptionPickThen("option-pick/seam8-03b-tapped-attacking-catalog-copy", func(ctx *Context, r game.OptionPicked) error {
	if r.Option == nil || r.Index < 0 || r.Index >= len(r.Carry) || len(r.Words) == 0 {
		return nil
	}
	return createTappedAttackingCatalogCopy(ctx, r.Words[0], r.Carry[r.Index])
})

// ConjureRandomCatalogCardIntoExileCastFree is "conjure a random <quality>
// card into exile. Until end of turn, you may cast that card without paying
// its mana cost" (Limitless Rekindling; Oko, Lord of the Fae's emblem): one
// catalog card with the filter's quality, drawn on the keyed pick stream,
// conjured face up into exile for ctx's controller, and a cast permission
// over that one object, free, at its normal timing, until end of turn
// (CR 601.2). Nothing with no pool or no match.
func ConjureRandomCatalogCardIntoExileCastFree(ctx *Context, f game.CatalogCardFilter, sourceName, label string) error {
	ids, err := ctx.Game.ConjureRandomCatalogCardForEffect(game.ConjureSpec{
		Player: ctx.Controller(),
		Source: ctx.Source(),
		Zone:   game.ZoneExile,
	}, f)
	if err != nil || len(ids) == 0 {
		return err
	}
	var cards []game.Card
	for _, id := range ids {
		if c, ok := ctx.Game.LookupCardForEffect(id); ok {
			cards = append(cards, c)
		}
	}
	if len(cards) == 0 {
		return nil
	}
	ctx.Game.GrantCastPermissionToCardsForEffect(game.CastPermission{
		Player:     ctx.Controller(),
		Zone:       game.ZoneExile,
		Duration:   ctx.Game.UntilEndOfTurnDuration(),
		Cost:       "{0}",
		CastOnly:   true,
		Source:     ctx.Source(),
		SourceName: sourceName,
		Label:      label,
	}, cards)
	return nil
}

// PlaneswalkersOnlyAttackTax is "creatures can't attack planeswalkers you
// control unless their controller pays <cost> for each of those creatures"
// (Onakke Oathkeeper; Oko, Lord of the Fae): the CR 508.1h attack tax with
// the planeswalker scope narrowed to attacks that name a planeswalker, so an
// attack on the player is free, charged per creature attacking one.
func PlaneswalkersOnlyAttackTax(cost, label string) game.AttackTax {
	t := ProtectingPlaneswalkers(AttackTax(cost, label))
	t.AppliesTo = func(q game.AttackTaxQuery) bool { return q.TargetKind == game.AttackTargetPlaneswalker }
	return t
}
