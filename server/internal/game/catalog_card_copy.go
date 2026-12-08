package game

import (
	"sort"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

// catalog_card_copy.go — "a copy of <a card that is not in the game>" (S82
// GAP8 seam S8-03, #6479): "create a copy of that card. You may cast the copy
// without paying its mana cost" (Mysterious Confluence, Really Charming
// Prince), "copy three instant cards chosen at random" (Jhoira of the Ghitu
// Avatar), and, through the effects package, a token copy of a named card and
// a permanent that becomes a copy of one (Ensoul Ring).
//
// CR 707.13: a copy of a card defined by its name takes its characteristics
// from the Oracle card reference. The engine's Oracle reference here is the
// catalog card pool (random_catalog_card.go, CatalogCardPool), the C2 catalog
// the owner chose for every random or named card from outside the game (Q2
// a): so no conjurable record is needed and whatever is copied can be played.
// CatalogTemplateForEffect reads one card's printed template from it.
//
// The copy is made and offered exactly as named_card_copy.go makes and offers
// a copy from a conjurable record (Garth One-Eye): a CardCopy, "not a card",
// in its owner's outside container (CR 400.11), offered through a ScopeCards
// cast permission that opens ZoneOutside, with the resolution_cast prompt over
// it so it is cast while the effect is still resolving (CR 707.12, CR 608.2g).
// What this file adds is the template source (the catalog, not the conjure
// registry) and a set of copies of which only some may be cast
// (CardCopyOffer.MaxCasts: Jhoira's "cast one of the copies"), which
// card_copy.go already prices for copies of cards in exile. A copy nobody
// casts ceases to exist (CR 707.10a, 704.5e), swept by the card-copy SBA.
//
// Nothing here is a field of Game or a func: the pool is the existing package
// hook and the offer is data, so the closure census does not move, and the
// snapshot is unchanged (a copy and its permission are the shapes Garth's
// already are).

// CatalogTemplateForEffect is the printed template of the catalog card with
// this oracle ID (CR 707.13's Oracle reference), or false when no pool is
// installed or the catalog has no such card.
func CatalogTemplateForEffect(oracleID string) (Card, bool) {
	if CatalogCardPool == nil {
		return Card{}, false
	}
	return CatalogCardPool.CatalogCardTemplate(oracleID)
}

// RandomCatalogCardsForEffect chooses up to n DIFFERENT catalog cards with the
// filter's quality at random ("three instant cards chosen at random"), from
// d's keyed pick stream, and returns their printed templates in the order
// drawn. Fewer when fewer match; none with no pool.
//
// Caller must hold g.mu (write).
func (g *Game) RandomCatalogCardsForEffect(d RandomDraw, f CatalogCardFilter, n int) []Card {
	if CatalogCardPool == nil || n <= 0 {
		return nil
	}
	var pool []string
	for _, c := range CatalogCardPool.CatalogCardFacts() {
		if f.Matches(c) {
			pool = append(pool, c.OracleID)
		}
	}
	var out []Card
	for len(out) < n && len(pool) > 0 {
		i := g.randForLocked(rngStream{kind: rngStreamPick, player: d.Player, source: d.Source}).IntN(len(pool))
		if t, ok := CatalogCardPool.CatalogCardTemplate(pool[i]); ok {
			out = append(out, t)
		}
		pool = append(pool[:i:i], pool[i+1:]...)
	}
	return out
}

// CopyCatalogCardsAndOfferCastForEffect creates, outside the game, a copy of
// each template (CR 707.13) for offer.Player, who owns them, and offers that
// player their cast on the offer's terms: offer.Cost "{0}" is "without paying
// its mana cost", "" its own cost; offer.MaxCasts > 0 is "cast up to N of the
// copies" (one permission over the set), zero offers each copy on its own.
// With offer.DuringResolution the resolution_cast prompt is queued inside the
// open resolution. It answers the copies' IDs, in template order; none for a
// player not in the game or no templates.
//
// Caller must hold g.mu in write mode.
func (g *Game) CopyCatalogCardsAndOfferCastForEffect(offer CardCopyOffer, templates []Card) []uuid.UUID {
	p := g.playerByIDLocked(offer.Player)
	if p == nil || p.Eliminated || len(templates) == 0 {
		return nil
	}
	if p.Sideboard == nil {
		p.Sideboard = newZone(ZoneOutside, p.ID)
	}
	made := make([]Card, 0, len(templates))
	ids := make([]uuid.UUID, 0, len(templates))
	for _, t := range templates {
		cp := g.newCardCopyLocked(t, p.ID)
		cp.AddKnower(p.ID)
		p.Sideboard.PushTop(cp)
		made = append(made, cp)
		ids = append(ids, cp.InstanceID)
	}
	perm := CastPermission{
		Player:      p.ID,
		Zone:        ZoneOutside,
		Duration:    g.UntilEndOfTurnDuration(),
		Cost:        offer.Cost,
		CostLess:    offer.CostLess,
		Timing:      offer.Timing,
		CastOnly:    true,
		LapseOnPass: LapseStaysOutside,
		FollowUp:    offer.FollowUp,
		Source:      offer.Source,
		SourceName:  offer.SourceName,
		Faces:       append([]int(nil), offer.Faces...),
	}
	if len(offer.Faces) == 0 {
		perm.Faces = nil
	}
	if offer.MaxCasts > 0 {
		perm.AnyNumber = true
		perm.CastsLeft = offer.MaxCasts
		perm.Label = offer.SourceName + " — cast up to " + strconv.Itoa(offer.MaxCasts) + " of the copies"
		g.GrantCastPermissionToCardsForEffect(perm, made)
	} else {
		for _, cp := range made {
			one := perm
			one.Label = offer.SourceName + " — cast a copy of " + cp.Name
			g.GrantCastPermissionToCardsForEffect(one, []Card{cp})
		}
	}
	if offer.DuringResolution {
		g.queueResolutionCastLocked(offer, ids)
	}
	return ids
}

// CatalogCardNamesForEffect lists the distinct names of the catalog cards
// with the filter's quality, sorted: the closed vocabulary of "choose a
// <quality> card name" when the card named is then copied (S8-03, Killer
// Cosplay, Gallery of Legends). None with no pool.
func CatalogCardNamesForEffect(f CatalogCardFilter) []string {
	if CatalogCardPool == nil {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	for _, c := range CatalogCardPool.CatalogCardFacts() {
		if c.Name == "" || seen[c.Name] || !f.Matches(c) {
			continue
		}
		seen[c.Name] = true
		out = append(out, c.Name)
	}
	sort.Strings(out)
	return out
}

// CatalogTemplateNamedForEffect is the printed template of the catalog card
// with this name and the filter's quality ("the card with the chosen name",
// CR 707.13), compared as card names are (case-insensitive, trimmed), or
// false. The first in oracle-ID order when two catalog cards share a name.
func CatalogTemplateNamedForEffect(name string, f CatalogCardFilter) (Card, bool) {
	if CatalogCardPool == nil {
		return Card{}, false
	}
	want := strings.ToLower(strings.TrimSpace(name))
	for _, c := range CatalogCardPool.CatalogCardFacts() {
		if strings.ToLower(strings.TrimSpace(c.Name)) == want && f.Matches(c) {
			return CatalogCardPool.CatalogCardTemplate(c.OracleID)
		}
	}
	return Card{}, false
}

// QueueCatalogCardNameChoiceKeyedForEffect asks `chooser` to choose a card
// name from the closed vocabulary `names` (CatalogCardNamesForEffect) while
// an effect resolves, and hands the answer to the keyed tail `then` as its
// Word, as QueueCardNameChoiceKeyedForEffect does. It returns uuid.Nil, and
// queues nothing, when the vocabulary is empty or the chooser has left: there
// is no name to choose, and the tail does not run.
//
// Caller must hold g.mu.
func (g *Game) QueueCatalogCardNameChoiceKeyedForEffect(chooser, source uuid.UUID, reason string, names []string, then KeyedTail) uuid.UUID {
	if len(names) == 0 {
		return uuid.Nil
	}
	c := PendingChoice{
		Kind:           PendingChoiceCardName,
		Chooser:        chooser,
		Count:          1,
		Source:         source,
		Reason:         reason,
		NameVocabulary: append([]string(nil), names...),
	}
	g.keyValueThenLocked(&c, then)
	return g.QueueChoiceForEffect(c)
}
