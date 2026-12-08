package game

import (
	"sync"
	"sync/atomic"
)

// all_zones_self.go — a card's own conditional characteristics that hold in
// every zone (S82 GAP10 seam S10-01, #6479).
//
//	Awestruck Cygnet  "As long as this card's intensity is 3 or more, it has
//	                   base power and toughness 4/4, has flying and
//	                   vigilance, and is named Radiant Swan."
//
// "This card" is the card in whatever zone it is (CR 113.6: an ability that
// names no zone of its own on a card that says "card" reaches the card
// wherever it is), so the card in a hand, a library, a graveyard, exile, the
// command zone and on the stack is named Radiant Swan, a 4/4 with flying and
// vigilance, exactly as the permanent is. Its own "cards you own named
// Awestruck Cygnet intensify" reads the name.
//
// # The shape
//
// Data, filed by catalog key at boot (effects.Spec.AllZonesSelf): the
// condition (a minimum intensity, intensity.go) and the characteristics it
// gives — a name (layer 3), keywords (layer 6) and a base power and
// toughness (layer 7b). Nothing is stamped on the card and nothing persists:
// the answer is a function of the card's catalog key and its intensity, so a
// restore and a replay read it the same way.
//
//   - On the battlefield it is an ordinary static ability of the card on
//     itself, which effects.Register builds from the same record (one row a
//     layer), so the layer pass orders it by the card's timestamp and a
//     removal of the card's abilities (CR 613.1f) takes it.
//   - Off the battlefield no layer pass runs, so effectiveOf applies it on
//     the printed baseline, before the card's perpetual changes (which are
//     later effects, by timestamp), and NamesOf answers the name. A card that
//     has lost its abilities (perpetually, or through a zone static) has no
//     such ability, so nothing applies.
//
// It is not a copiable value (CR 707.2): a copy has the printed ability and
// its own intensity, so a copy of a Radiant Swan is an Awestruck Cygnet
// until its own intensity is 3. A face-down object has no catalog key (CR
// 708.2a) and is not reached.

// AllZonesSelf is a card's own conditional characteristics in every zone.
type AllZonesSelf struct {
	// Text is the printed sentence, the label of its battlefield rows.
	Text string
	// MinIntensity is the condition: the card's intensity is at least this
	// (IntensityOf). Zero is no condition.
	MinIntensity int
	// Name, when set, is the card's name (layer 3).
	Name string
	// Keywords are keywords it has (layer 6), in canonical spelling.
	Keywords []string
	// SetsPT sets base power and toughness to Power and Toughness
	// (layer 7b).
	SetsPT           bool
	Power, Toughness int
}

// allZonesSelfIndex is the catalog-wide table, by catalog key. Written at
// boot from effects.Register, read-only afterwards — the contract every
// Catalog* hook carries. allZonesSelfAny keeps the readers (NamesOf runs for
// every name check) to one atomic load while no card files one.
var (
	allZonesSelfIndex = struct {
		sync.RWMutex
		byKey map[string]*AllZonesSelf
	}{byKey: map[string]*AllZonesSelf{}}
	allZonesSelfAny atomic.Bool
)

// IndexAllZonesSelf files `self` under `key`. Called once per card from
// effects.Register; a nil `self` files nothing.
func IndexAllZonesSelf(key string, self *AllZonesSelf) {
	if key == "" || self == nil {
		return
	}
	own := *self
	own.Keywords = append([]string(nil), self.Keywords...)
	allZonesSelfIndex.Lock()
	allZonesSelfIndex.byKey[key] = &own
	allZonesSelfIndex.Unlock()
	allZonesSelfAny.Store(true)
}

// Holds reports whether the record's condition holds for c now.
func (s *AllZonesSelf) Holds(c *Card) bool {
	if s == nil {
		return false
	}
	if s.MinIntensity > 0 {
		n, ok := IntensityOf(c)
		return ok && n >= s.MinIntensity
	}
	return true
}

// allZonesSelfOff is the card's record when it applies off the battlefield
// now: the card files one, is not a permanent (offBattlefieldSelfOf's two
// marks), still has its abilities, and the condition holds. Nil otherwise,
// which is every card but a few: one atomic load.
func allZonesSelfOff(c *Card) *AllZonesSelf {
	if !allZonesSelfAny.Load() || c == nil {
		return nil
	}
	if c.effective != nil || c.EnteredBattlefieldAt != 0 || c.faceDownPermanent() {
		return nil
	}
	if c.hasPerpetualAbilityLoss() || (c.zoneLayered != nil && c.zoneLayered.AbilitiesRemoved) {
		return nil
	}
	key := catalogKeyOf(c)
	if key == "" {
		return nil
	}
	allZonesSelfIndex.RLock()
	s := allZonesSelfIndex.byKey[BaseCatalogKey(key)]
	allZonesSelfIndex.RUnlock()
	if !s.Holds(c) {
		return nil
	}
	return s
}

// applyAllZonesSelfOffBattlefield writes the record onto an off-battlefield
// baseline, in layer order. The baseline's slices may be shared (the printed
// cache's read-only rule), so a grown list is a new slice.
func applyAllZonesSelfOffBattlefield(c *Card, ch *Characteristic) {
	s := allZonesSelfOff(c)
	if s == nil {
		return
	}
	if s.Name != "" {
		ch.Name = s.Name
	}
	for _, kw := range s.Keywords {
		ch.Abilities = AppendKeywordAbility(ch.Abilities[:len(ch.Abilities):len(ch.Abilities)], kw)
	}
	if s.SetsPT {
		ch.Power, ch.Toughness = s.Power, s.Toughness
	}
}

// allZonesSelfName is the card's name from its record off the battlefield,
// or "" when none applies.
func allZonesSelfName(c *Card) string {
	if s := allZonesSelfOff(c); s != nil {
		return s.Name
	}
	return ""
}
