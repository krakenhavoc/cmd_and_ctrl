package game

import (
	"strings"

	"github.com/google/uuid"
)

// cast_as_free.go — S82 GAP9 seam S9-11 (#6479): a cast an effect offers
// during its resolution that may be made ONLY as another card, following
// a cast-as permission (seam S8-25, cast_as.go).
//
//	Imaginary Friends (Plane)  "Players may cast spells as though they were
//	                            other cards legal in this game's format
//	                            with the same type and mana cost. ...
//	                            Whenever chaos ensues, exile cards from the
//	                            top of your library until you reveal a
//	                            nonland card. You may cast that card
//	                            without paying its mana cost, but only as
//	                            another card following this plane's first
//	                            ability."
//
// The cast is made during the resolution (CR 608.2g), where nobody holds
// priority, so the S8-25 declaration row is not open. The engine asks the
// declaration itself instead, first: the closed card-name prompt over the
// catalog cards the named permission lets this card be cast as (the same
// vocabulary as a cast_as_chosen row). The answer stamps the card as that
// card (declareCastAsLocked, the record a row would write) and only then is
// the card offered, free, through the ordinary resolution_cast prompt
// (OfferResolutionCastForEffect). So the only cast the offer can make is a
// cast as another card: the card is already that card when the permission
// is stamped, and the cast-time check (checkCastAsDeclarationLocked)
// refuses it, undoing the stamp, if the permission has lapsed meanwhile.
// "You may": the decline is the resolution_cast prompt's own. A card that
// is not cast is its own card again at once (the continuation
// castAsFreeUndo), and stays in exile.
//
// Nothing here is a field of Game or a func reachable from it: the prompt
// carries the source, slot and card as data (KeyedTail), the record is
// data on the card, and the two keys below are registered tails. The
// closure census does not move.

// OfferCastAsAnotherCardFreeForEffect offers `player` the cast of `cardID`
// (in exile) without paying its mana cost, but only as another card under
// the cast-as permission at `slot` of the object `sourceID` (a permanent or
// a command-zone object, such as a face-up plane). It does nothing when the
// source no longer carries that permission for `player`, the card is not
// in exile, the permission does not reach it, or no catalog card is one it
// may be cast as.
//
// Caller must hold g.mu (write).
func (g *Game) OfferCastAsAnotherCardFreeForEffect(player, sourceID uuid.UUID, slot int, cardID uuid.UUID, sourceName string) {
	gr, card, ok := g.castAsFreeGrantLocked(player, sourceID, slot, cardID)
	if !ok || CatalogCardPool == nil {
		return
	}
	names := g.castAsVocabularyLocked([]castAsGrant{gr}, printedValuesOf(*card))
	if len(names) == 0 {
		return
	}
	c := PendingChoice{
		Kind:           PendingChoiceCardName,
		Chooser:        player,
		Count:          1,
		Source:         cardID,
		Reason:         sourceName + " — choose the card to cast " + card.Name + " as",
		NameVocabulary: names,
	}
	g.keyValueThenLocked(&c, KeyedTail{
		Ref:    castAsFreeTail,
		Player: player,
		Source: cardID,
		Carry:  []uuid.UUID{sourceID},
		N:      slot,
		Words:  []string{sourceName},
	})
	g.QueueChoiceForEffect(c)
}

// castAsFreeGrantLocked finds the permission at `slot` of the object
// `sourceID` in force for `player`, and the card `cardID` in exile that it
// reaches.
func (g *Game) castAsFreeGrantLocked(player, sourceID uuid.UUID, slot int, cardID uuid.UUID) (castAsGrant, *Card, bool) {
	var gr castAsGrant
	found := false
	for _, cand := range g.castAsGrantsLocked(player) {
		if cand.source.InstanceID == sourceID && cand.slot == slot {
			gr, found = cand, true
			break
		}
	}
	if !found || g.Exile == nil {
		return castAsGrant{}, nil, false
	}
	for i := range g.Exile.Cards {
		card := &g.Exile.Cards[i]
		if card.InstanceID != cardID {
			continue
		}
		if card.CastAs != nil || card.Owner != player || !g.castAsReaches(gr, printedValuesOf(*card), ZoneExile) {
			return castAsGrant{}, nil, false
		}
		return gr, card, true
	}
	return castAsGrant{}, nil, false
}

// castAsFreeTail is the name prompt's answer: the card (Source) is stamped
// as the catalog card named (Word) and offered free during the resolution.
// A card that has left exile, or a name the permission no longer allows,
// offers nothing. An on-disk key: never renamed, never reused.
var castAsFreeTail = RegisterTail("cast-as/free-cast", func(g *Game, o TailOutcome) error {
	t := o.Tail
	if len(t.Carry) == 0 || CatalogCardPool == nil {
		return nil
	}
	sourceName := ""
	if len(t.Words) > 0 {
		sourceName = t.Words[0]
	}
	gr, card, ok := g.castAsFreeGrantLocked(t.Player, t.Carry[0], t.N, t.Source)
	if !ok {
		return nil
	}
	own := printedValuesOf(*card)
	want := strings.ToLower(strings.TrimSpace(t.Word))
	if want == "" {
		return nil
	}
	for _, f := range CatalogCardPool.CatalogCardFacts() {
		if strings.ToLower(strings.TrimSpace(f.Name)) != want || !castAsTargetAllowed(gr, own, f) {
			continue
		}
		tmpl, ok := CatalogCardPool.CatalogCardTemplate(f.OracleID)
		if !ok {
			continue
		}
		g.declareCastAsLocked(card, t.Player, tmpl, gr)
		perm := CastPermission{
			Player:      t.Player,
			Zone:        ZoneExile,
			Cost:        "{0}",
			Timing:      TimingFlash,
			CastOnly:    true,
			Duration:    g.UntilEndOfTurnDuration(),
			LapseOnPass: LapseStaysInExile,
			Source:      gr.source.InstanceID,
			SourceName:  sourceName,
			Label:       sourceName + " — cast it as " + f.Name + " without paying its mana cost",
		}
		id := card.InstanceID
		if !g.OfferResolutionCastForEffect(ResolutionCastOffer{
			Chooser:      t.Player,
			Source:       gr.source.InstanceID,
			Reason:       sourceName,
			Cards:        []uuid.UUID{id},
			Permission:   &perm,
			Keyword:      MayCastKeywordFreeCast,
			AcceptLabel:  "Cast it as " + f.Name,
			DeclineLabel: "Don't cast it",
			Then:         castAsFreeUndo,
			Carry:        []uuid.UUID{id},
		}) {
			// No resolution open: nothing may be cast now.
			g.undoCastAsDeclarationLocked(id)
		}
		return nil
	}
	return nil
})

// castAsFreeUndo is the resolution_cast prompt's continuation: a card of
// the carry that was not cast is its own card again (it was only declared
// for this cast). An on-disk key: never renamed, never reused.
var castAsFreeUndo = RegisterChooseCardsThen("cast-as/free-cast-undo", func(g *Game, cc CardsChosen) error {
	for _, id := range cc.Carry {
		g.undoCastAsDeclarationLocked(id)
	}
	return nil
})

// undoCastAsDeclarationLocked restores a card still only declared as
// another card (not cast) to its own values.
func (g *Game) undoCastAsDeclarationLocked(id uuid.UUID) {
	card, _ := g.castAsCardLocked(id)
	if card == nil || card.CastAs == nil || !card.CastAs.Declared {
		return
	}
	card.restoreCastAs()
	g.layerVersion.Add(1)
}
