package game

import (
	"sync"

	"github.com/google/uuid"
)

// commander_statics.go — S82 GAP11 seam S11-11 (#6479): a static that
// functions while its card is your commander, in whatever zone the card is
// (The Goblin Mastermind, Unknown Event playtest):
//
//	"As long as you control The Goblin Mastermind or it's your commander,
//	 permanents you control are Kindred Goblins in addition to their other
//	 types. The same is true for spells you control and cards that you own
//	 that aren't on the battlefield."
//
// CR 113.6b: "An ability that states which zones it functions in functions
// only from those zones." This one states two conditions: on the battlefield
// it is an ordinary static of the permanent ("as long as you control"), and
// off it, it works while the card is its owner's commander, which is an
// attribute of the card that it keeps through every zone change (CR 903.3).
// So the static is declared once, as a battlefield static (or a zone layer
// one, AffectsZones), with StaticAbility.WhileCommander set, and two gathers
// read the flag:
//
//   - the layer pass (activeStaticAbilitiesLocked) binds the permanent half
//     from the commander card wherever it sits off the battlefield
//     (commanderContinuousEffectsLocked);
//   - the zone layer step (zoneLayerSourcesLocked) binds the half over spells
//     and cards the same way.
//
// The source is the card as it sits in that zone, copied by value with its
// owner as the "you" of its abilities (CR 108.4a, 109.5), or the spell's
// controller on the stack, exactly as declaredZoneStaticsLocked binds a
// graveyard static. It counts only while that player is the one whose
// commander it is (Card.CommanderPlayer): a commander Barce made someone
// else's (S10-03) is not its owner's commander. On the battlefield nothing
// changes: the permanent's controller is "you", whoever's commander it is.
//
// The flag is catalog data, never persisted. The walk is every object off the
// battlefield, one bool read each (Card.IsCommander) before the catalog key,
// and only while some registered card declares such a static.

// commanderStaticIndex is the catalog-wide set of keys that declare a
// WhileCommander static. Written at boot from effects.Register, read-only
// afterwards — the contract every Catalog* hook carries.
var commanderStaticIndex = struct {
	sync.RWMutex
	keys map[string]bool
}{keys: map[string]bool{}}

// IndexCommanderStatics records that `key` declares a static with
// WhileCommander. Called once per card from effects.Register.
func IndexCommanderStatics(key string, statics []StaticAbility) {
	if key == "" {
		return
	}
	for _, s := range statics {
		if s.WhileCommander {
			commanderStaticIndex.Lock()
			commanderStaticIndex.keys[key] = true
			commanderStaticIndex.Unlock()
			return
		}
	}
}

func declaresCommanderStatics(key string) bool {
	commanderStaticIndex.RLock()
	ok := commanderStaticIndex.keys[key]
	commanderStaticIndex.RUnlock()
	return ok
}

func commanderStaticsIndexed() bool {
	commanderStaticIndex.RLock()
	ok := len(commanderStaticIndex.keys) > 0
	commanderStaticIndex.RUnlock()
	return ok
}

// forEachCommanderStaticSourceLocked calls fn with each commander off the
// battlefield whose catalog entry declares a WhileCommander static, bound as
// the source of its abilities (see the file comment), while it is the
// commander of the player who is its "you". fn may keep the pointer: each is
// a copy of its own.
//
// Caller must hold g.mu.
func (g *Game) forEachCommanderStaticSourceLocked(fn func(src *Card, zone ZoneKind)) {
	if !commanderStaticsIndexed() {
		return
	}
	g.forEachObjectOffBattlefieldLocked(func(c *Card, zone ZoneKind) {
		if !c.IsCommander || c.CardCopy || c.PrepareCopy || !declaresCommanderStatics(catalogKeyOf(c)) {
			return
		}
		// S9-16: a card that lost all its abilities where it is has no
		// static there (CR 613.1f).
		if g.zoneAbilitiesRemovedLocked(c, zone) {
			return
		}
		you := c.Owner
		if zone == ZoneStack {
			// CR 108.4, 109.5: a spell's "you" is its controller.
			if item := g.StackMeta[c.InstanceID]; item != nil && item.Controller != uuid.Nil {
				you = item.Controller
			} else if c.Controller != uuid.Nil {
				you = c.Controller
			}
		}
		if c.CommanderPlayer() != you {
			return
		}
		if p := g.playerByIDLocked(you); p == nil || p.Eliminated {
			return
		}
		src := *c
		src.Controller = you
		fn(&src, zone)
	})
}

// commanderStaticLiveLocked reports whether some commander off the
// battlefield has a WhileCommander static right now: the zone layer step's
// liveness gate reads it (zoneLayerStaticIsLiveLocked).
//
// Caller must hold g.mu.
func (g *Game) commanderStaticLiveLocked() bool {
	live := false
	g.forEachCommanderStaticSourceLocked(func(*Card, ZoneKind) { live = true })
	return live
}

// commanderContinuousEffectsLocked is the layer pass's half: the battlefield
// statics of each commander off the battlefield that functions there while it
// is its owner's commander ("permanents you control are Kindred Goblins").
// The timestamp is the source's last battlefield entry, as a graveyard
// static's is (declaredZoneStaticsLocked says why).
//
// Caller must hold g.mu.
func (g *Game) commanderContinuousEffectsLocked() []ContinuousEffect {
	var out []ContinuousEffect
	g.forEachCommanderStaticSourceLocked(func(src *Card, _ ZoneKind) {
		for _, ab := range staticAbilitiesOf(src) {
			if !ab.WhileCommander || !StaticFunctionsFromZone(ab, ZoneBattlefield) ||
				ab.AffectsSpells || ab.GrantZone != "" || len(ab.AffectsZones) > 0 {
				continue
			}
			out = append(out, staticContinuousEffect{
				ability:   ab,
				source:    src,
				timestamp: src.EnteredBattlefieldAt,
				live:      false,
			})
		}
	})
	return out
}

// commanderZoneLayerSourcesLocked is the zone layer step's half: the statics
// over spells and cards off the battlefield of each such commander ("spells
// you control and cards that you own that aren't on the battlefield").
//
// Caller must hold g.mu.
func (g *Game) commanderZoneLayerSourcesLocked() []zoneLayerSource {
	var out []zoneLayerSource
	g.forEachCommanderStaticSourceLocked(func(src *Card, _ ZoneKind) {
		for _, ab := range staticAbilitiesOf(src) {
			if !ab.WhileCommander || len(ab.AffectsZones) == 0 || ab.AppliesTo == nil || ab.Apply == nil {
				continue
			}
			ts := staticTimestamp(src, ab, src.EnteredBattlefieldAt)
			out = append(out, zoneLayerSource{
				eff:   staticContinuousEffect{ability: ab, source: src, timestamp: ts, live: false},
				layer: ab.Layer,
				ts:    ts,
			})
		}
	})
	return out
}
