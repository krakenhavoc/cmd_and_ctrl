package game

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/google/uuid"
)

// perpetual.go — perpetual changes beyond a keyword (S82 GAP7 seam
// S7-04, #6479; ADR 0099 amendment 2026-11-24).
//
// "Perpetually" is an Alchemy word the Comprehensive Rules do not
// define. The cards' own rule is that a perpetual change belongs to the
// CARD: it follows it into every zone and through every zone change, so
// a creature card that "perpetually gets +1/+1" in a hand is a 3/3 in
// the hand, on the stack, on the battlefield and in the graveyard
// afterwards. Card.PerpetualKeywords (#5948) holds the keyword half.
// This file holds everything else the S7-04 cards say: "perpetually gets
// +X/+Y", "perpetually has base power and toughness X/Y", "perpetually
// loses all abilities", "perpetually gains '<text ability>'", and types
// and colours.
//
// # The record
//
// Card.Perpetual is a list of PerpetualMod, each one Mod from the
// scoped-effect vocabulary (scoped_effects.go) with the CR 613.7
// timestamp it was applied at. It is DATA: a ModKind string and its
// parameters, a granted ability a catalog bundle key (ADR 0093), never a
// func on the card. So the closure census does not move, a snapshot
// carries the list verbatim (cardSnapshot.Perpetual), and a restore
// point naming a kind or a bundle this binary does not have is refused
// (ErrUnknownEffectKey), exactly as a scoped-effect record would be.
// Only the kinds in perpetualModKinds may be recorded; they are the ones
// a perpetual card prints, and each is one a layer applies to the
// object itself.
//
// # Where it applies
//
//   - On the battlefield, the layer pass gathers each mod as a
//     continuous effect on that permanent, in the mod's own layer and at
//     its own timestamp (perpetualContinuousEffectsLocked), by the same
//     adapter a scoped-effect record uses. So "perpetually gets -2/-0" is
//     a layer 7c modification that a later 7b "base power 0" does not
//     erase, "perpetually loses all abilities" is a CR 613.1f removal in
//     layer 6 that takes the card's printed and catalog abilities and an
//     EARLIER perpetual grant, and a LATER perpetual grant survives it
//     (CR 613.6).
//   - Off the battlefield (a hand, a library, a graveyard, exile, the
//     command zone, a spell on the stack) no layer pass runs, so
//     effectiveOf folds the mods onto the baseline in layer order
//     (applyPerpetualOffBattlefield): types, colours, abilities, base
//     power and toughness, then power and toughness changes. A granted
//     bundle is skipped there: each one the S7-04 cards grant is a
//     permanent's ability ("this creature attacks each combat if able",
//     "at the beginning of each upkeep, this creature …"), which does
//     nothing in any other zone.
//
// # What it is not
//
// Not a copiable value (CR 707.2): a copy of the card copies what it
// prints, not what happened to it. A copy effect applied TO the card
// leaves the card's own perpetual changes in place, because they are
// the card's. Not a counter, so nothing that removes counters touches
// it. CR 400.7's resets (MoveCard) leave it alone.
type PerpetualMod struct {
	// Mod is the change, one of perpetualModKinds.
	Mod Mod `json:"mod"`
	// Timestamp is the CR 613.7 timestamp the change was made at; the
	// mods one instruction makes share one.
	Timestamp int64 `json:"timestamp"`
	// SourceName names the card whose effect made the change, for the
	// log and an operator. Last-known information is enough.
	SourceName string `json:"sourceName,omitempty"`
}

// perpetualModKinds are the kinds Card.Perpetual may carry. Each is a
// layer kind (modKinds) applied to the object itself.
var perpetualModKinds = map[ModKind]bool{
	ModAddTypes:         true, // layer 4: "perpetually becomes a <type> in addition to its other types"
	ModAddSubtypes:      true, // layer 4
	ModSetCreatureTypes: true, // layer 4: "perpetually becomes a Dragon" (the creature types are replaced)
	ModSetColors:        true, // layer 5: "perpetually becomes <colour>"
	ModAddColors:        true, // layer 5
	ModAddKeywords:      true, // layer 6: a keyword gained after a perpetual "loses all abilities"
	ModRemoveKeywords:   true, // layer 6: "perpetually loses <keyword>" (double team, S7-15)
	ModLoseAllAbilities: true, // layer 6: "perpetually loses all abilities"
	ModGrantAbilities:   true, // layer 6: "perpetually gains '<text ability>'"
	ModSetBasePower:     true, // layer 7b: "perpetually has base power …"
	ModSetBaseToughness: true, // layer 7b
	ModModifyPT:         true, // layer 7c: "perpetually gets +X/+Y"
	// ModIntensify is not a layer kind: "<card> intensifies by N"
	// (intensity.go, S7-14). The layer gather and the off-battlefield
	// fold skip it; IntensityOf reads it.
	ModIntensify:   true,
	ModRemoveTypes: true, // layer 4: "perpetually becomes an artifact" (it loses its other card types)
	// ModAddSupertypes is a commander "promoted to legendary" for the
	// rest of the game (commander_variants.go, S7-22).
	ModAddSupertypes: true, // layer 4

	ModPerpetualCostLess:       true, // read by the cast pricer: "perpetually gains 'This spell costs {N} less to cast'" (perpetual_cost.go)
	ModPerpetualCostMore:       true, // read by the cast pricer: "... costs {N} more to cast"
	ModPerpetualLoyaltyCostAdd: true, // read by LoyaltyAdjustedCostForEffect: "loyalty abilities of this planeswalker cost an additional [+N]" (perpetual_loyalty_cost.go)

	// S8-01 (perpetual kinds II): "its mana cost perpetually becomes {5}"
	// and "perpetually incorporates {1}{G}" (perpetual_mana_cost.go), and
	// "it perpetually loses this ability" for one of the card's own
	// printed rows (layer 6, own_ability_removal.go).
	ModSetManaCost:    true,
	ModIncorporate:    true,
	ModLoseOwnAbility: true, // layer 6

	// S82 GAP12 (#6479): "This card's name becomes the card name of your
	// choice" (_____): a name change that belongs to the CARD, in every
	// zone and through every zone change (perpetual_name.go). Layer 3
	// (CR 612.8).
	ModSetName: true,
}

// PerpetualModKindAllowed reports whether a perpetual change may be the
// given kind.
func PerpetualModKindAllowed(k ModKind) bool { return perpetualModKinds[k] }

// perpetualModProblem is why a mod cannot be recorded perpetually, or "".
func perpetualModProblem(m Mod) string {
	if !perpetualModKinds[m.Kind] {
		return fmt.Sprintf("mod kind %q is not a perpetual change", m.Kind)
	}
	if m.Kind == ModGrantAbilities && len(m.Grants) == 0 {
		return "a perpetual grant names no ability bundle"
	}
	if m.Kind == ModSetName && strings.TrimSpace(m.Text) == "" {
		return "a perpetual setName mod names no name"
	}
	if problem := setCreatureTypesModProblem(m); problem != "" {
		return problem
	}
	if problem := perpetualManaCostModProblem(m); problem != "" {
		return problem
	}
	if problem := loseOwnAbilityModProblem(m); problem != "" {
		return problem
	}
	return ""
}

// PerpetuallyModifyForEffect is "<card> perpetually <mods>": the mods
// are added to the CARD's own perpetual list (Card.Perpetual), sharing
// one fresh timestamp, and apply to it from now on in every zone. The
// card may be in any zone. A card that is gone changes nothing and is
// not an error (the instruction has nothing to change, CR 608.2b's
// "does as much as possible").
//
// It PANICS on a mod perpetualModProblem refuses: that is a programming
// error in the card file, caught by its first test, as an unknown
// scoped-effect kind is.
//
// Caller must hold g.mu in write mode.
func (g *Game) PerpetuallyModifyForEffect(cardID uuid.UUID, sourceName string, mods ...Mod) error {
	for _, m := range mods {
		if problem := perpetualModProblem(m); problem != "" {
			panic("game: PerpetuallyModifyForEffect: " + problem)
		}
	}
	if len(mods) == 0 {
		return nil
	}
	c := g.findCardByIDLocked(cardID)
	if c == nil {
		return nil
	}
	ts := timeNowUnixNano()
	// A fresh slice: a clone may share the old one.
	next := make([]PerpetualMod, 0, len(c.Perpetual))
	next = append(next, c.Perpetual...)
	for _, m := range mods {
		next = append(next, PerpetualMod{Mod: cloneMod(m), Timestamp: ts, SourceName: sourceName})
	}
	c.Perpetual = next
	g.layerVersion.Add(1)
	g.recomputeLayersLocked()
	return nil
}

// cloneMod copies the slices of a perpetual mod, so the record owns
// them. The kinds perpetualModKinds allows carry nothing else.
func cloneMod(m Mod) Mod {
	m.Types = slices.Clone(m.Types)
	m.Subtypes = slices.Clone(m.Subtypes)
	m.Colors = slices.Clone(m.Colors)
	m.Keywords = slices.Clone(m.Keywords)
	m.Grants = slices.Clone(m.Grants)
	return m
}

// hasPerpetualAbilityLoss reports whether the card perpetually lost all
// its abilities at some point.
func (c *Card) hasPerpetualAbilityLoss() bool {
	for _, p := range c.Perpetual {
		if p.Mod.Kind == ModLoseAllAbilities {
			return true
		}
	}
	return false
}

// PerpetualPTDelta is the sum of the card's perpetual power and
// toughness changes ("perpetually gets +X/+Y"), for a test or a view.
func (c Card) PerpetualPTDelta() (power, toughness int) {
	for _, p := range c.Perpetual {
		if p.Mod.Kind == ModModifyPT {
			power += p.Mod.Power
			toughness += p.Mod.Toughness
		}
	}
	return power, toughness
}

// perpetualContinuousEffectsLocked is the battlefield half: each
// permanent's perpetual mods as continuous effects on that permanent, in
// their own layers at their own timestamps. One more source list into
// activeStaticAbilitiesLocked's gather, as the stickers are. The source
// the adapter is handed is a stub naming no object, so a perpetual
// change is never "silenced" by its card losing its abilities: the
// change is the card's, not an ability of it.
//
// Caller must hold g.mu in write mode (the layer pass does).
func (g *Game) perpetualContinuousEffectsLocked() []ContinuousEffect {
	if g.Battlefield == nil {
		return nil
	}
	var records []ScopedEffect
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if len(c.Perpetual) == 0 || c.faceDownPermanent() {
			continue
		}
		for _, p := range c.Perpetual {
			if p.Mod.Kind == ModIntensify {
				continue // not a layer kind (intensity.go)
			}
			records = append(records, ScopedEffect{
				Affected:   []AffectedObject{{ID: c.InstanceID}},
				Mods:       []Mod{p.Mod},
				SourceName: p.SourceName,
				Controller: c.Controller,
				Timestamp:  p.Timestamp,
				Label:      "perpetual",
			})
		}
	}
	if len(records) == 0 {
		return nil
	}
	return adaptScopedEffects(records)
}

// applyPerpetualOffBattlefield is the perpetual half of effectiveOf for
// an object no layer pass reaches: the mods in layer order (4, 5, 6, 7b,
// 7c) and by timestamp within a layer. It never writes through a shared
// baseline: every changed list is a new slice.
func applyPerpetualOffBattlefield(c *Card, ch *Characteristic) {
	if c == nil || len(c.Perpetual) == 0 || c.faceDownPermanent() {
		return
	}
	mods := append([]PerpetualMod(nil), c.Perpetual...)
	sort.SliceStable(mods, func(i, j int) bool {
		li, si := perpetualOrder(mods[i].Mod.Kind)
		lj, sj := perpetualOrder(mods[j].Mod.Kind)
		if li != lj {
			return li < lj
		}
		if si != sj {
			return si < sj
		}
		return mods[i].Timestamp < mods[j].Timestamp
	})
	for _, p := range mods {
		m := p.Mod
		switch m.Kind {
		case ModSetName:
			// Layer 3, CR 612.8: it has only the name set.
			ch.Name = m.Text
		case ModAddTypes:
			ch.Types = unionStrings(ch.Types, m.Types)
		case ModRemoveTypes:
			ch.Types = removeStrings(ch.Types, m.Types)
		case ModAddSubtypes:
			ch.Subtypes = unionStrings(ch.Subtypes, m.Subtypes)
		case ModSetCreatureTypes:
			ch.setCreatureTypes(m.Subtypes)
		case ModAddSupertypes:
			ch.addSupertypes(m.Supertypes)
		case ModSetColors:
			ch.Colors = slices.Clone(m.Colors)
		case ModAddColors:
			ch.Colors = unionStrings(ch.Colors, m.Colors)
		case ModLoseAllAbilities:
			// Its own abilities and every keyword it has so far. A
			// grant another object's static makes to a card in this
			// zone (zone_grants.go) is that static's, and stays.
			ch.Abilities = nil
			ch.AbilitiesRemoved = true
		case ModAddKeywords:
			for _, kw := range m.Keywords {
				ch.Abilities = AppendKeywordAbility(ch.Abilities[:len(ch.Abilities):len(ch.Abilities)], kw)
			}
		case ModRemoveKeywords:
			kept := make([]string, 0, len(ch.Abilities))
			for _, a := range ch.Abilities {
				if !slices.Contains(m.Keywords, a) {
					kept = append(kept, a)
				}
			}
			ch.Abilities = kept
		case ModSetBasePower:
			ch.Power = m.Power
		case ModSetBaseToughness:
			ch.Toughness = m.Toughness
		case ModModifyPT:
			ch.Power += m.Power
			ch.Toughness += m.Toughness
		}
	}
}

// perpetualOrder is a kind's layer and sublayer, for the off-battlefield
// fold.
func perpetualOrder(k ModKind) (Layer, SubLayer) {
	spec := modKinds[k]
	return spec.layer, spec.subLayer
}

// unknownPerpetualKeys is the restore check for Card.Perpetual: a kind
// this binary does not allow, or a bundle it does not register, refuses
// the file (ErrUnknownEffectKey), as a scoped-effect record's would.
func unknownPerpetualKeys(cards []cardSnapshot) []string {
	var unknown []string
	for i := range cards {
		for _, p := range cards[i].Perpetual {
			if !perpetualModKinds[p.Mod.Kind] {
				unknown = append(unknown, "perpetual mod kind "+string(p.Mod.Kind))
				continue
			}
			if p.Mod.Kind == ModGrantAbilities {
				unknown = append(unknown, unknownGrantBundles(p.Mod.Grants)...)
			}
		}
	}
	return unknown
}

// unknownPerpetualSnapshotKeys walks every zone a snapshot carries cards
// in.
func (s *GameSnapshot) unknownPerpetualSnapshotKeys() []string {
	zones := []*zoneSnapshot{s.Battlefield, s.Stack, s.Exile, s.PhasedOut}
	for i := range s.Seats {
		p := &s.Seats[i]
		zones = append(zones, p.Library, p.Hand, p.Graveyard, p.Command, p.Emblems, p.Companion, p.Sideboard, p.AttractionDeck, p.Junkyard)
	}
	var unknown []string
	for _, z := range zones {
		if z != nil {
			unknown = append(unknown, unknownPerpetualKeys(z.Cards)...)
		}
	}
	return unknown
}

// removeStrings is a without the strings in b, as a new slice.
func removeStrings(a, b []string) []string {
	out := make([]string, 0, len(a))
	for _, s := range a {
		if !slices.Contains(b, s) {
			out = append(out, s)
		}
	}
	return out
}

// perpetualChangesTypes reports whether the card carries a perpetual
// change to its types or subtypes (added or, for "perpetually becomes an
// artifact", removed), so a type read off the battlefield has
// to go through the fold (applyPerpetualOffBattlefield) and not the type line.
func perpetualChangesTypes(c *Card) bool {
	for i := range c.Perpetual {
		if k := c.Perpetual[i].Mod.Kind; k == ModAddTypes || k == ModRemoveTypes || k == ModAddSubtypes || k == ModSetCreatureTypes {
			return true
		}
	}
	return false
}

// perpetualSetsCreatureTypes reports whether c carries a perpetual "becomes a
// <creature type>" that replaces its creature types (S8-02: Veko, Death's
// Doorkeeper), so a creature type read off the battlefield is the fold's
// answer alone.
func perpetualSetsCreatureTypes(c *Card) bool {
	for i := range c.Perpetual {
		if c.Perpetual[i].Mod.Kind == ModSetCreatureTypes {
			return true
		}
	}
	return false
}

// perpetualChangesSupertypes reports whether c carries a perpetual
// supertype change (a commander promoted to legendary, S7-22), so a
// supertype read off the battlefield folds it in.
func perpetualChangesSupertypes(c *Card) bool {
	for i := range c.Perpetual {
		if c.Perpetual[i].Mod.Kind == ModAddSupertypes {
			return true
		}
	}
	return false
}
