package game

import "sync"

// zone_ability_removal.go — S82 GAP9 seam S9-16 (#6479): a CR 613.1f
// removal over cards OFF the battlefield. Yixlid Jailer:
//
//	"Cards in graveyards lose all abilities."
//
// The zone layer step stamps the removal on each card it reaches
// (zone_layers.go: Characteristic.AbilitiesRemoved on Card.zoneLayered),
// and lostAllAbilities reads that stamp, so every reader of a card's
// ability key (catalogAbilityKeyOf) finds none: its triggers from a
// graveyard and its activated abilities there.
//
// Three doors are asked BEFORE or OUTSIDE the pass that writes the stamp,
// so they ask the live sources directly through zoneAbilitiesRemovedLocked:
//
//   - the statics a card has in a graveyard (static_zones.go), which the
//     battlefield pass gathers before the zone step runs;
//   - the card's own text opening a zone to a cast (cardOpensZoneLocked:
//     flashback, escape, "you may cast this card from your graveyard"),
//     which reads the catalog key, not the ability key, by design;
//   - the replacements a card has in a graveyard (dredge,
//     gatherOneGraveyardReplacementsLocked).
//
// The answer is the live battlefield's: a source that is on the
// battlefield with its abilities (as the last pass judged) and declares a
// RemovesAbilities static whose AffectsZones covers the zone and whose
// AppliesTo accepts the card. A permission or grant ANOTHER object gives
// the card is that object's ability, and is not touched.

// zoneRemovalIndex is the catalog-wide set of keys that declare a
// removal over cards off the battlefield. Written at boot through
// IndexZoneLayers, read-only afterwards.
var zoneRemovalIndex = struct {
	sync.RWMutex
	keys map[string]bool
	any  bool
}{keys: map[string]bool{}}

func indexZoneRemoval(key string, statics []StaticAbility) {
	for _, s := range statics {
		if len(s.AffectsZones) > 0 && s.RemovesAbilities {
			zoneRemovalIndex.Lock()
			zoneRemovalIndex.keys[key] = true
			zoneRemovalIndex.any = true
			zoneRemovalIndex.Unlock()
			return
		}
	}
}

func declaresZoneRemoval(key string) bool {
	zoneRemovalIndex.RLock()
	ok := zoneRemovalIndex.keys[key]
	zoneRemovalIndex.RUnlock()
	return ok
}

func anyZoneRemovalDeclared() bool {
	zoneRemovalIndex.RLock()
	ok := zoneRemovalIndex.any
	zoneRemovalIndex.RUnlock()
	return ok
}

// zoneAbilitiesRemovedLocked reports whether a live static removes all
// abilities from `c`, a card in `zone` off the battlefield. False, after
// one flag read, in every game whose catalog declares no such static.
//
// Caller must hold g.mu.
func (g *Game) zoneAbilitiesRemovedLocked(c *Card, zone ZoneKind) bool {
	if c == nil || zone == ZoneBattlefield || !anyZoneRemovalDeclared() || CatalogStaticAbilities == nil {
		return false
	}
	found := false
	check := func(src *Card) bool {
		if !declaresZoneRemoval(catalogKeyOf(src)) || src.HasLostAllAbilities() {
			return true
		}
		for _, ab := range staticAbilitiesOf(src) {
			if !ab.RemovesAbilities || ab.AppliesTo == nil {
				continue
			}
			covers := false
			for _, z := range ab.AffectsZones {
				if z == zone {
					covers = true
					break
				}
			}
			if covers && ab.AppliesTo(c, g, src) {
				found = true
				return false
			}
		}
		return true
	}
	if g.Battlefield != nil {
		for i := range g.Battlefield.Cards {
			if !check(&g.Battlefield.Cards[i]) {
				return true
			}
		}
	}
	g.forEachCommandSourceLocked(check)
	return found
}
