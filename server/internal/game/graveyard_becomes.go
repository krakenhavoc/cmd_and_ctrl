package game

import "github.com/google/uuid"

// graveyard_becomes.go — a one-shot type-changing effect on a card in a
// graveyard (Microscope, Mystery Booster 2 playtest; S82 #6479):
//
//	"{T}: Target permanent card in a graveyard becomes a 0/0 black Germ
//	 creature in addition to its other colors and types until end of turn.
//	 (This effect ends if it leaves the graveyard.)"
//
// A continuous effect from a resolved ability (CR 611.2a) on an object
// that is not on the battlefield. It is recorded, as plain data, on the
// turn's tally with the object it names (ID and epoch, CR 400.7: once
// the card leaves the graveyard it is a new object and the record no
// longer names it), and the zone layer step (zone_layers.go) applies it
// after the battlefield statics that reach graveyards: layer 4 adds its
// types and subtypes (CR 613.1d), layer 5 its colours (CR 613.1e) and
// layer 7b its base power and toughness (CR 613.4b), so the type, colour
// and P/T readers see a creature card. It ends at cleanup with every
// "until end of turn" effect (CR 514.2).

// GraveyardBecomesRecord is one such effect.
type GraveyardBecomesRecord struct {
	// Card is the graveyard card, as the object it was.
	Card ObjectRef `json:"card"`
	// Source is the object whose ability made the effect.
	Source uuid.UUID `json:"source"`
	// Timestamp orders it among the effects of its layers (CR 613.7).
	Timestamp int64 `json:"timestamp"`
	// AddTypes, AddSubtypes and AddColors are added to the card's own
	// ("in addition to its other colors and types"). Colours are letters.
	AddTypes    []string `json:"addTypes,omitempty"`
	AddSubtypes []string `json:"addSubtypes,omitempty"`
	AddColors   []string `json:"addColors,omitempty"`
	// SetPT sets base power and toughness to Power/Toughness.
	SetPT     bool `json:"setPT,omitempty"`
	Power     int  `json:"power,omitempty"`
	Toughness int  `json:"toughness,omitempty"`
}

// GraveyardCardBecomesForEffect starts a GraveyardBecomesRecord on the
// card `cardID` if it is in a graveyard. Reports whether it did.
//
// Caller must hold g.mu.
func (g *Game) GraveyardCardBecomesForEffect(source, cardID uuid.UUID, r GraveyardBecomesRecord) bool {
	z := g.FindCardZoneForEffect(cardID)
	if z == nil || z.Kind != ZoneGraveyard {
		return false
	}
	c := g.findCardByIDLocked(cardID)
	if c == nil {
		return false
	}
	r.Card = ObjectRef{ID: cardID, Epoch: c.ObjectEpoch}
	r.Source = source
	r.Timestamp = timeNowUnixNano()
	r.AddTypes = append([]string(nil), r.AddTypes...)
	r.AddSubtypes = append([]string(nil), r.AddSubtypes...)
	r.AddColors = append([]string(nil), r.AddColors...)
	g.TurnTally.GraveyardBecomes = append(g.TurnTally.GraveyardBecomes, r)
	g.layerVersion.Add(1)
	g.recomputeLayersLocked()
	return true
}

// graveyardBecomesLive reports whether a record could still apply.
func (g *Game) graveyardBecomesLive() bool { return len(g.TurnTally.GraveyardBecomes) > 0 }

// graveyardBecomesSourcesLocked turns the live records into zone layer
// sources, each matching only the object it names while that object is
// in a graveyard.
//
// Caller must hold g.mu.
func (g *Game) graveyardBecomesSourcesLocked() []zoneLayerSource {
	var out []zoneLayerSource
	for _, r := range g.TurnTally.GraveyardBecomes {
		r := r
		names := func(target *Card, _ *Game, _ *Card) bool {
			return target.InstanceID == r.Card.ID && target.ObjectEpoch == r.Card.Epoch
		}
		add := func(layer Layer, sub SubLayer, apply func(c *Characteristic)) {
			out = append(out, zoneLayerSource{
				eff: staticContinuousEffect{ability: StaticAbility{
					Layer:        layer,
					SubLayer:     sub,
					AffectsZones: []ZoneKind{ZoneGraveyard},
					AppliesTo:    names,
					Apply: func(c *Characteristic, _ *Card, _ *Game, _ *Card) {
						apply(c)
					},
				}, timestamp: r.Timestamp, live: true},
				layer: layer,
				ts:    r.Timestamp,
			})
		}
		if len(r.AddTypes) > 0 || len(r.AddSubtypes) > 0 {
			add(Layer4Type, 0, func(c *Characteristic) {
				c.Types = appendMissing(c.Types, r.AddTypes)
				c.Subtypes = appendMissing(c.Subtypes, r.AddSubtypes)
			})
		}
		if len(r.AddColors) > 0 {
			add(Layer5Color, 0, func(c *Characteristic) { c.Colors = appendMissing(c.Colors, r.AddColors) })
		}
		if r.SetPT {
			add(Layer7PT, SubLayer7B_Set, func(c *Characteristic) { c.Power, c.Toughness = r.Power, r.Toughness })
		}
	}
	return out
}

// appendMissing appends each of `add` not already in `to`.
func appendMissing(to, add []string) []string {
	for _, a := range add {
		found := false
		for _, t := range to {
			if t == a {
				found = true
				break
			}
		}
		if !found {
			to = append(to, a)
		}
	}
	return to
}
