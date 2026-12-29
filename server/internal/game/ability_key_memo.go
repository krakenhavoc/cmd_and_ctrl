package game

import (
	"strings"
	"sync"
)

// ability_key_memo.go — composeAbilityKey without a new string per ask
// (#7231, #3615 perf7).
//
// A permanent with a granted ability (ADR 0093) answers
// CatalogAbilityKey with the composite "own|grant:a|grant:b…". That key
// is asked once per permanent per gate, per view and per payment
// search, and every ask built the string again: in the wide table's
// slowest game it was 14% of all the bytes allocated. The composite is
// a pure function of the own key and the grant keys, so a repeat is
// answered with the string built the first time. The answer is the same
// string, byte for byte; only who allocated it changes.

// composedAbilityKeyLimit bounds the memo, as mergedDefMemoLimit bounds
// its neighbour: the distinct (own key, grant keys) pairs a process
// sees are few, and reaching the bound clears the memo rather than
// evicting, because a rebuild is cheap and correct. A var for the test
// that crosses the bound.
var composedAbilityKeyLimit = 4096

// composedAbilityKey is one kept composite: the non-empty grant keys it
// was built from, in order, and the composite.
type composedAbilityKey struct {
	grants []string
	key    string
}

// matches reports whether grants' non-empty keys are e.grants, in order.
func (e *composedAbilityKey) matches(grants []GrantedAbility) bool {
	i := 0
	for _, g := range grants {
		if g.Key == "" {
			continue
		}
		if i >= len(e.grants) || e.grants[i] != g.Key {
			return false
		}
		i++
	}
	return i == len(e.grants)
}

// composedAbilityKeys is the memo, by own key. Process-wide and behind
// its own lock: ability keys are read under many games' read locks at
// once. A kept slice is never written after it is stored.
var composedAbilityKeys struct {
	mu sync.RWMutex
	m  map[string][]composedAbilityKey
	n  int
}

func resetComposedAbilityKeys() {
	composedAbilityKeys.mu.Lock()
	composedAbilityKeys.m, composedAbilityKeys.n = nil, 0
	composedAbilityKeys.mu.Unlock()
}

// composeAbilityKey appends layered grant keys to an own key. The own
// key may be empty: an object with no text of its own still has the
// abilities other effects gave it (ADR 0093 Decision 2 §1), and the
// composite "|grant:<a>" is what says so. A grant with no key adds
// nothing. A repeat allocates nothing (see the file comment). A
// permanent on the battlefield reaches it only when the layer pass's
// stamp misses (ability_key_stamp.go, #10098).
func composeAbilityKey(own string, grants []GrantedAbility) string {
	if len(grants) == 0 {
		return own
	}
	composedAbilityKeys.mu.RLock()
	kept := composedAbilityKeys.m[own]
	composedAbilityKeys.mu.RUnlock()
	for i := range kept {
		if kept[i].matches(grants) {
			return kept[i].key
		}
	}
	key, keys := buildAbilityKey(own, grants)
	composedAbilityKeys.mu.Lock()
	defer composedAbilityKeys.mu.Unlock()
	if composedAbilityKeys.m == nil || composedAbilityKeys.n >= composedAbilityKeyLimit {
		composedAbilityKeys.m, composedAbilityKeys.n = make(map[string][]composedAbilityKey, 64), 0
	}
	// Copy on write: a reader may still hold the slice it loaded.
	prev := composedAbilityKeys.m[own]
	next := make([]composedAbilityKey, len(prev), len(prev)+1)
	copy(next, prev)
	composedAbilityKeys.m[own] = append(next, composedAbilityKey{grants: keys, key: key})
	composedAbilityKeys.n++
	return key
}

// buildAbilityKey builds the composite, and the non-empty grant keys it
// was built from for the memo.
func buildAbilityKey(own string, grants []GrantedAbility) (string, []string) {
	keys := make([]string, 0, len(grants))
	var b strings.Builder
	b.Grow(len(own) + len(grants)*(len(grantKeySeparator)+len(GrantKeyPrefix)+24))
	b.WriteString(own)
	for _, g := range grants {
		if g.Key == "" {
			continue
		}
		b.WriteString(grantKeySeparator)
		b.WriteString(g.Key)
		keys = append(keys, g.Key)
	}
	return b.String(), keys
}
