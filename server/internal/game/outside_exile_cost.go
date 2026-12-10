package game

import (
	"sort"
	"strings"

	"github.com/google/uuid"
)

// outside_exile_cost.go — an additional cost paid with cards from outside
// the game (S82 GAP12, #6479): Greatest Show in the Multiverse's "As an
// additional cost to cast this spell, exile five instant and/or sorcery
// cards you own with the same artist and different names from outside the
// game."
//
// The clause is the ExileCost every exile-N-cards cost already is (the
// candidate walk, the validator, the payer and the cast's `exile_ids`), with
// From set to ZoneOutside, so the pile it reads is the caster's own
// outside-the-game container, Player.Sideboard (ADR 0191: a seated
// sideboard; ADR 0198: cards named from the card database are minted there,
// see outside_cost_naming.go). Two pieces are new:
//
//   - a SET RULE over the named cards, ExileCost.SameArtist and
//     DistinctNames: one illustrator credited on every printing named (a
//     credit "A & B" credits both, ArtistsOf) and no two names alike. It is
//     data on the clause, read by the validator, the payable check, the
//     view's payability and the bot's pick through one function each;
//   - the PAYMENT: a card outside the game is in no zone the card index
//     reaches (CR 400.11c), so it does not go through the exit primitive. It
//     moves from the container into exile as the other outside-to-exile
//     door moves a card (ExileFromOutsideForEffect): face up, known to the
//     table, linked to the spell object when the clause links (CR 607.2a),
//     and announced as a zone change from outside the game. No replacement
//     window opens, as none opens for a card a wish brings into a hand.
//
// A cost is paid while casting (CR 601.2h), so the cards are exiled even if
// the spell is later countered. A permanent spell's link moves to the
// permanent it becomes (CR 607.2q, relinkCostExilesLocked), which is how
// the Saga's chapters find "the exiled cards".

// FromOutside reports whether the clause exiles cards the payer owns from
// outside the game (From: ZoneOutside). Nil-safe.
func (e *ExileCost) FromOutside() bool {
	return e != nil && e.From == ZoneOutside
}

// HasSetRule reports whether the clause judges the named cards as a set
// (SameArtist or DistinctNames). Nil-safe.
func (e *ExileCost) HasSetRule() bool {
	return e != nil && (e.SameArtist || e.DistinctNames)
}

// SetRuleMet reports whether `cards` meet the clause's set rule. A clause
// with none is met by anything. Nil-safe.
func (e *ExileCost) SetRuleMet(cards []Card) bool {
	if e == nil {
		return true
	}
	if e.SameArtist && !CardsShareAnArtist(cards) {
		return false
	}
	if e.DistinctNames && !CardNamesDiffer(cards) {
		return false
	}
	return true
}

// CardsShareAnArtist reports whether one illustrator is credited on the
// printing of every card in `cards` ("with the same artist"), compared
// case-insensitively. A card with no printing (a token, a hand-built card)
// has art by no one and shares an artist with nothing. An empty set shares
// nothing.
func CardsShareAnArtist(cards []Card) bool {
	return len(sharedArtists(cards)) > 0
}

// sharedArtists is the lower-cased illustrators credited on every card's
// printing, sorted.
func sharedArtists(cards []Card) []string {
	if len(cards) == 0 {
		return nil
	}
	common := map[string]bool{}
	for _, a := range ArtistsOf(&cards[0]) {
		common[strings.ToLower(a)] = true
	}
	for i := 1; i < len(cards) && len(common) > 0; i++ {
		here := map[string]bool{}
		for _, a := range ArtistsOf(&cards[i]) {
			here[strings.ToLower(a)] = true
		}
		for a := range common {
			if !here[a] {
				delete(common, a)
			}
		}
	}
	out := make([]string, 0, len(common))
	for a := range common {
		out = append(out, a)
	}
	sort.Strings(out)
	return out
}

// ExileCostSetPickForEffect is one payment of a clause with a set rule
// from the cards its walk offers, or nil when no N of them meet it (CR
// 118.3: the cost can't be paid). The payable check, the cast gate and the
// bot enumerator all read it, so "payable" and "a payment exists" are one
// answer. For SameArtist it tries each illustrator credited among the
// options, alphabetically, and takes the first card of each name in pile
// order; without SameArtist it takes the first card of each name.
//
// Caller must hold g.mu (read or write).
func (g *Game) ExileCostSetPickForEffect(playerID, sourceID uuid.UUID, cost *ExileCost) []uuid.UUID {
	if cost == nil || cost.AnyNumber || cost.CountFromX {
		return nil
	}
	n := g.ExileCostCountForEffect(playerID, cost)
	if n <= 0 {
		return nil
	}
	ids := g.ExileCostOptionsForEffect(playerID, sourceID, cost)
	cards := g.exileCostCardsLocked(playerID, cost, ids)
	if len(cards) < n {
		return nil
	}
	pick := func(keep func(*Card) bool) []uuid.UUID {
		var out []uuid.UUID
		var picked []Card
		for i := range cards {
			c := cards[i]
			if !keep(&c) {
				continue
			}
			if cost.DistinctNames && !CardNamesDiffer(append(picked[:len(picked):len(picked)], c)) {
				continue
			}
			out = append(out, c.InstanceID)
			picked = append(picked, c)
			if len(out) == n {
				if cost.SetRuleMet(picked) {
					return out
				}
				return nil
			}
		}
		return nil
	}
	if !cost.SameArtist {
		return pick(func(*Card) bool { return true })
	}
	seen := map[string]bool{}
	var artists []string
	for i := range cards {
		for _, a := range ArtistsOf(&cards[i]) {
			if k := strings.ToLower(a); !seen[k] {
				seen[k] = true
				artists = append(artists, a)
			}
		}
	}
	sort.Slice(artists, func(i, j int) bool { return strings.ToLower(artists[i]) < strings.ToLower(artists[j]) })
	for _, a := range artists {
		if out := pick(func(c *Card) bool { return ArtBy(c, a) }); out != nil {
			return out
		}
	}
	return nil
}

// payOutsideExileCostLocked pays an outside clause: each named card leaves
// the caster's container for exile, face up and known to every seat,
// linked to `link` when it is set (the spell object, for a clause that
// links), and announced as a zone change from outside the game. The cards
// were validated a moment ago and nothing between can take them, so a card
// that is no longer there is a bug and refuses the payment.
//
// Caller must hold g.mu (write) and have validated the list.
func (g *Game) payOutsideExileCostLocked(playerID, sourceID uuid.UUID, ids []uuid.UUID, link PermissionCardRef) error {
	p := g.playerByIDLocked(playerID)
	if p == nil || p.Sideboard == nil || g.Exile == nil {
		return ErrCardNotFound
	}
	for _, id := range ids {
		if _, err := MoveCard(p.Sideboard, g.Exile, id); err != nil {
			return ErrCardNotFound
		}
		if c := findZoneCard(g.Exile, id); c != nil {
			c.Owner = p.ID
			c.Controller = p.ID
		}
		g.markCardKnownInZoneLocked(g.Exile, id)
		if link.ID != uuid.Nil {
			stampExiledWithLocked(g.Exile, id, link, AbilityRef{}, g.Turn.Seq)
		}
		g.EmitEvent(Event{
			Kind:    EventZoneMove,
			Actor:   p.ID,
			Source:  sourceID,
			CardID:  id,
			OldZone: ZoneOutside,
			NewZone: ZoneExile,
		})
	}
	return nil
}
