package game

import (
	"slices"

	"github.com/google/uuid"
)

// perpetual_entry.go — "perpetually gains 'This creature enters with an
// additional shield counter on it'" (S82 GAP7 f129, #6479: Brokers' Safeguard,
// Spara's Bodyguard).
//
// A perpetual change belongs to the CARD in every zone (perpetual.go), so a
// gained entry clause has to work from the zone the card enters FROM: a hand, a
// stack, an exile, where no layer pass runs and CatalogKey is the card's own
// oracle key. The CR 614 pipeline reads an entering card's own replacement
// effects through CatalogReplacements(CatalogKey(card)); this composes the
// bundles of the card's perpetual ability grants onto that key, exactly as a
// layered grant composes onto a permanent's (catalogAbilityKeyOf), so the
// bundle's Replacements (merged into the composite's) are the entering card's
// own. Nothing else about a card in a hand changes: an ability of a card that
// is not on the battlefield still functions only where it says it does
// (CR 113.6).

// catalogEntryKeyOf is the catalog key the replacement pipeline reads an
// entering card's own entry replacements under: its own key, composed with
// the bundles its perpetual grants name.
func catalogEntryKeyOf(c *Card) string {
	key := catalogKeyOf(c)
	if len(c.Perpetual) == 0 {
		return key
	}
	return composeAbilityKey(key, perpetualEntryGrantsOf(c))
}

// entryKeyWithoutOwnAbilities is catalogEntryKeyOf for a card that would
// enter with none of its own abilities (#7650, CR 614.12): only the
// perpetual grants the removal left it, by the entry look-ahead's answer
// (`kept`, CR 613.6's timestamp order). "" when there are none.
func entryKeyWithoutOwnAbilities(c *Card, kept []GrantedAbility) string {
	if len(c.Perpetual) == 0 || len(kept) == 0 {
		return ""
	}
	return composeAbilityKey("", slices.DeleteFunc(perpetualEntryGrantsOf(c), func(gr GrantedAbility) bool {
		return !slices.ContainsFunc(kept, func(k GrantedAbility) bool { return k.Key == gr.Key })
	}))
}

// perpetualEntryGrantsOf is the ability bundles a card's perpetual grants
// name, as key parts.
func perpetualEntryGrantsOf(c *Card) []GrantedAbility {
	var grants []GrantedAbility
	for _, p := range c.Perpetual {
		if p.Mod.Kind != ModGrantAbilities {
			continue
		}
		for _, k := range p.Mod.Grants {
			grants = append(grants, GrantedAbility{Key: k})
		}
	}
	return grants
}

// perpetualGrantedAbilitiesOf is the card's perpetual ability grants as the
// GrantedAbility rows a zone grant is (zone_grants.go), in the order they were
// made: the data the activated-ability rows of a card off the battlefield read.
// The activator is the card's owner: a card in a graveyard is activated by its
// owner (CR 602.2).
func perpetualGrantedAbilitiesOf(c *Card) []GrantedAbility {
	if len(c.Perpetual) == 0 {
		return nil
	}
	var out []GrantedAbility
	for _, p := range c.Perpetual {
		if p.Mod.Kind != ModGrantAbilities {
			continue
		}
		for _, k := range p.Mod.Grants {
			out = append(out, GrantedAbility{Key: k, Source: c.InstanceID, Activator: c.Owner})
		}
	}
	return out
}

// perpetualFromStackTriggersOf is the "When you cast this spell" rows of a
// card's perpetual grants (Racketeer Boss's grant): a spell on the stack has no
// layer pass, so triggersOf (the card's own key) does not see them. Only the
// FromStack rows matter here; every other row of a bundle watches from the
// battlefield or a zone the bundle declares.
func perpetualFromStackTriggersOf(c *Card) []TriggeredAbility {
	if len(c.Perpetual) == 0 || CatalogTriggers == nil {
		return nil
	}
	var out []TriggeredAbility
	for _, p := range c.Perpetual {
		if p.Mod.Kind != ModGrantAbilities {
			continue
		}
		for _, k := range p.Mod.Grants {
			for _, t := range CatalogTriggers(k) {
				if t.FromStack {
					out = append(out, t)
				}
			}
		}
	}
	return out
}

// PerpetuallyRemoveGrantForEffect is "<card> perpetually loses this ability"
// for a gained bundle: it removes the first perpetual grant of `key` from the
// card's record (one grant, so a card that gained the bundle twice keeps the
// other). A card that is gone, or has no such grant, changes nothing.
//
// Caller must hold g.mu in write mode.
func (g *Game) PerpetuallyRemoveGrantForEffect(cardID uuid.UUID, key string) {
	c := g.findCardByIDLocked(cardID)
	if c == nil {
		return
	}
	gk := GrantKey(key)
	for i, p := range c.Perpetual {
		if p.Mod.Kind != ModGrantAbilities {
			continue
		}
		for j, k := range p.Mod.Grants {
			if k != gk {
				continue
			}
			// A fresh slice: a clone may share the old one.
			next := make([]PerpetualMod, 0, len(c.Perpetual))
			next = append(next, c.Perpetual[:i]...)
			if len(p.Mod.Grants) > 1 {
				kept := p
				kept.Mod.Grants = append(append([]string(nil), p.Mod.Grants[:j]...), p.Mod.Grants[j+1:]...)
				next = append(next, kept)
			}
			next = append(next, c.Perpetual[i+1:]...)
			c.Perpetual = next
			g.layerVersion.Add(1)
			g.recomputeLayersLocked()
			return
		}
	}
}
