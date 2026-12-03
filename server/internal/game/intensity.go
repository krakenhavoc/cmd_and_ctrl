package game

import (
	"github.com/google/uuid"
)

// intensity.go — Intensity (S82 GAP7 seam S7-14, #6479; built on S7-04's
// Card.Perpetual and S7-06's owned-card walk).
//
// Intensity is an MTG Arena (Alchemy) mechanic the Comprehensive Rules do
// not define. The cards' own rules, as Arena prints them:
//
//   - "Starting intensity N" is printed on the card: the card has an
//     intensity, and it is N until something intensifies the card.
//   - "<card> intensifies by N" ("intensifies" alone is by 1) raises the
//     card's intensity by N. The change belongs to the CARD, perpetually:
//     it follows the card into every zone and through every zone change,
//     as every other perpetual change does (perpetual.go).
//   - "Cards you own named X intensify by N" and "All Chorus cards you own
//     intensify by N" raise every such card the player owns in every zone
//     of the game: the battlefield, the stack, exile, and every library,
//     hand, graveyard and command zone (OwnedCardsNamedForEffect's walk).
//   - "X's intensity" / "this spell's intensity" is the number.
//
// # The record
//
// Starting intensity is catalog data, CardDef.StartingIntensity (with
// HasIntensity, since 0 is a legal start). Each intensify is one
// PerpetualMod of the kind ModIntensify, its Amount the N, appended to
// the card's Card.Perpetual with its timestamp. So nothing new is stored
// on Card, the snapshot carries the record in the list it already
// carries (additively: an older binary refuses the unknown kind, as the
// list's contract says), a duplicate conjured from the card (S7-13)
// carries its intensity, and no func is reachable from Game.
//
// ModIntensify is a perpetual kind only, not a layer kind: it is not in
// modKinds, the layer gather (perpetualContinuousEffectsLocked) and the
// off-battlefield fold skip it, and a scoped effect may not record it.
//
// The intensity is read, never cached: IntensityOf sums the start and
// the record. A static that reads it ("creatures you control get +X/+0,
// where X is Minthara's intensity") is a layer-time read, so an
// intensify re-runs the layer pass.
//
// A copy of the card (CR 707) has the printed start, which is catalog
// data the copy's key resolves to, and none of the card's own perpetual
// record, which is not copiable.

// ModIntensify is one "intensifies by N" in a card's perpetual record.
// Amount is the N. Only Card.Perpetual carries it.
const ModIntensify ModKind = "intensify"

// IntensityOf is the card's intensity and whether it has one: a card
// whose catalog definition prints "Starting intensity N", or that has
// been intensified, has one (a card intensified without a printed start
// starts at 0).
func IntensityOf(c *Card) (int, bool) {
	if c == nil || c.faceDownPermanent() {
		// CR 708.2: a face-down permanent is a card with no text.
		return 0, false
	}
	n, has := 0, false
	if d := catalogDef(catalogKeyOf(c)); d != nil && d.HasIntensity {
		n, has = d.StartingIntensity, true
	}
	for _, p := range c.Perpetual {
		if p.Mod.Kind == ModIntensify {
			n += p.Mod.Amount
			has = true
		}
	}
	return n, has
}

// Intensity is IntensityOf for a card value (0 when it has none).
func (c Card) Intensity() int {
	n, _ := IntensityOf(&c)
	return n
}

// IntensityForEffect is the intensity of the card `cardID` in whatever
// zone it is now, or 0 when it is gone or has none.
//
// Caller must hold g.mu.
func (g *Game) IntensityForEffect(cardID uuid.UUID) int {
	n, _ := IntensityOf(g.findCardByIDLocked(cardID))
	return n
}

// IntensifyForEffect is "<each card> intensifies by n": one ModIntensify
// on each card's perpetual record, sharing one timestamp, wherever the
// card is. A card that is gone, a token and a copy of a card (which are
// not cards with a record of their own) are skipped; n <= 0 does
// nothing. It reports how many cards intensified.
//
// Caller must hold g.mu in write mode.
func (g *Game) IntensifyForEffect(sourceName string, n int, cardIDs ...uuid.UUID) int {
	if n <= 0 {
		return 0
	}
	ts := timeNowUnixNano()
	count := 0
	for _, id := range cardIDs {
		c := g.findCardByIDLocked(id)
		if c == nil || c.CardCopy || c.PrepareCopy || IsTokenPtr(c) {
			continue
		}
		next := make([]PerpetualMod, 0, len(c.Perpetual)+1)
		next = append(next, c.Perpetual...)
		next = append(next, PerpetualMod{Mod: Mod{Kind: ModIntensify, Amount: n}, Timestamp: ts, SourceName: sourceName})
		c.Perpetual = next
		count++
	}
	if count > 0 {
		g.layerVersion.Add(1)
		g.recomputeLayersLocked()
	}
	return count
}

// OwnedCardsWithSubtypeForEffect is every card `owner` owns with the
// subtype `subtype` in every zone of the game ("All Chorus cards you
// own"), over the same walk as OwnedCardsNamedForEffect: not outside the
// game, not phased out, not a token or a copy of a card. A permanent's
// subtypes are its current ones; elsewhere the card's own, with its
// perpetual changes.
//
// Caller must hold g.mu.
func (g *Game) OwnedCardsWithSubtypeForEffect(owner uuid.UUID, subtype string) []uuid.UUID {
	var out []uuid.UUID
	g.eachIndexedZoneLocked(func(_ cardSlot, _ int, z *Zone) bool {
		for i := range z.Cards {
			c := &z.Cards[i]
			if c.Owner != owner || c.CardCopy || c.PrepareCopy || IsTokenPtr(c) {
				continue
			}
			if hasSubtype(c, subtype) {
				out = append(out, c.InstanceID)
			}
		}
		return false
	})
	return out
}
