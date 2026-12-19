package effects

import (
	"sync/atomic"
	"unsafe"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// def_lookup_cache.go — #7006: the catalog lookup, answered by the
// identity of the key string.
//
// Every Catalog* hook asks LookupDef for the card it is handed, so one
// view of a big board looks the same card up again in every stamper and
// every board walk: CPU profiles of four-seat bot tables put the lookup
// (a string-keyed map of the whole catalog, a hash and a key compare
// that miss the cache) at a seventh of the room's view rebuild. Nearly
// every key is a card's own catalog key, a string the card carries and
// every copy of the card shares, so the same lookup arrives with the
// same string, the same bytes at the same address.
//
// defCache remembers, in a fixed direct-mapped table indexed by that
// address, the answer LookupDef gave for a key string. A slot answers
// only a string with the slot's own address and length: the entry holds
// the string it was filled for, which keeps those bytes alive, and Go
// strings are immutable, so a string at that address with that length
// is that key. Any other key misses and asks the map, as before. A key
// built fresh for each call (a composite of grants) simply misses.
//
// The catalog is written at registration and, in tests, after it, so
// every write goes through FileDef or ForgetDef, which bump defGen: an
// entry filled under an older generation is not read. Nothing else
// writes Defs (TestDefsAreWrittenOnlyThroughFileDef, in tests/).
//
// Safe for concurrent use: many games read the catalog at once. A slot
// is one atomic pointer to an immutable entry.

// DefCacheSlots is the size of the table: a power of two.
const DefCacheSlots = 1 << 13

type defCacheEntry struct {
	key string
	def *game.CardDef
	gen uint64
}

var (
	defCache [DefCacheSlots]atomic.Pointer[defCacheEntry]
	defGen   atomic.Uint64
)

// defsChanged invalidates every cached answer. Every writer of Defs
// calls it after writing.
func defsChanged() { defGen.Add(1) }

// defCacheSlot is the slot for a key string's address.
func defCacheSlot(p *byte) *atomic.Pointer[defCacheEntry] {
	h := uintptr(unsafe.Pointer(p))
	return &defCache[(h>>4^h>>17)&(DefCacheSlots-1)]
}

// cachedLookupDef is LookupDefUncached through defCache: the same answer.
func cachedLookupDef(key string) *game.CardDef {
	if key == "" {
		return LookupDefUncached(key)
	}
	p := unsafe.StringData(key)
	slot := defCacheSlot(p)
	gen := defGen.Load()
	if e := slot.Load(); e != nil && e.gen == gen && len(e.key) == len(key) && unsafe.StringData(e.key) == p {
		return e.def
	}
	d := LookupDefUncached(key)
	slot.Store(&defCacheEntry{key: key, def: d, gen: gen})
	return d
}
