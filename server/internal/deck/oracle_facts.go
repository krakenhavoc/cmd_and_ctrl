package deck

import (
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// oracle_facts.go is game.OracleFactsSource over the loaded Scryfall index
// (S82 seam S8-12, #6479): the facts of a card's oracle text that Un cards
// ask about, computed from the text on first use and kept until the index
// is reloaded. main.go installs it as game.OracleTextFacts.

var _ game.OracleFactsSource = (*Collection)(nil)

// oracleFactsCache holds computed facts for one index load.
type oracleFactsCache struct {
	mu       sync.Mutex
	loadedAt time.Time
	facts    map[string]game.OracleFacts
	kinds    []string
}

// oracleFactsCaches is per Collection; a Collection is built once at boot,
// so a package map keyed by it stays small. Kept off the Collection struct
// so its zero value and its tests are untouched.
var oracleFactsCaches sync.Map // *Collection -> *oracleFactsCache

// lockedOracleCache returns the collection's cache, locked, emptied first
// when the index was reloaded since it was filled. The caller unlocks it.
func (col *Collection) lockedOracleCache() *oracleFactsCache {
	v, _ := oracleFactsCaches.LoadOrStore(col, &oracleFactsCache{})
	cache := v.(*oracleFactsCache)
	cache.mu.Lock()
	if at := col.idx.LoadedAt(); cache.facts == nil || !at.Equal(cache.loadedAt) {
		cache.loadedAt = at
		cache.facts = map[string]game.OracleFacts{}
		cache.kinds = nil
	}
	return cache
}

// OracleFactsOfCard is the facts of a Scryfall card's oracle text: of face
// `face` when it is one of the card's faces, or of every face's text read
// together when face < 0 (a single-faced card has one text).
func OracleFactsOfCard(c cards.Card, face int) game.OracleFacts {
	f := oracleTextFactsOfCard(c, face)
	// S10-11: a Food token all_parts links to the card counts as well as
	// one its text creates (Peregrin Took's "an additional Food token").
	f.CreatesFood = f.CreatesFood || (face < 0 && CanCreateFoodTokens(c))
	return f
}

// oracleTextFactsOfCard is OracleFactsOfCard's reading of the text alone.
func oracleTextFactsOfCard(c cards.Card, face int) game.OracleFacts {
	if len(c.CardFaces) == 0 {
		return game.OracleFactsFromText(ownNames(c), c.OracleText, c.Keywords, false)
	}
	if face >= 0 && face < len(c.CardFaces) {
		return game.OracleFactsFromText(ownNames(c), c.CardFaces[face].OracleText, c.Keywords, true)
	}
	parts := make([]game.OracleFacts, 0, len(c.CardFaces))
	for _, f := range c.CardFaces {
		parts = append(parts, game.OracleFactsFromText(ownNames(c), f.OracleText, c.Keywords, true))
	}
	return game.MergeOracleFacts(parts...)
}

// OracleFacts is game.OracleFactsSource's reader.
func (col *Collection) OracleFacts(oracleID string, face int) (game.OracleFacts, bool) {
	if col == nil || col.idx == nil {
		return game.OracleFacts{}, false
	}
	id, err := uuid.Parse(oracleID)
	if err != nil {
		return game.OracleFacts{}, false
	}
	if face < 0 {
		face = -1
	}
	key := oracleID + "/" + strconv.Itoa(face)
	cache := col.lockedOracleCache()
	defer cache.mu.Unlock()
	if f, ok := cache.facts[key]; ok {
		return f, true
	}
	c, ok := col.idx.FindByOracleID(id)
	if !ok {
		return game.OracleFacts{}, false
	}
	f := OracleFactsOfCard(c, face)
	if face < 0 {
		f.Tokens = col.tokensOf(c) // S10-11: the whole card's tokens
	}
	cache.facts[key] = f
	return f, true
}

// PrintedCounterKinds is game.OracleFactsSource's list: every kind of
// counter a card a player can own refers to, sorted.
func (col *Collection) PrintedCounterKinds() []string {
	if col == nil || col.idx == nil {
		return nil
	}
	cache := col.lockedOracleCache()
	defer cache.mu.Unlock()
	if cache.kinds == nil {
		seen := map[string]bool{}
		col.idx.EachOracle(func(c cards.Card, _ int) {
			if !collectible(c) {
				return
			}
			for _, k := range OracleFactsOfCard(c, -1).CounterKinds {
				seen[k] = true
			}
		})
		kinds := make([]string, 0, len(seen))
		for k := range seen {
			kinds = append(kinds, k)
		}
		slices.Sort(kinds)
		cache.kinds = kinds
	}
	return slices.Clone(cache.kinds)
}

// NonlandCardName is game.OracleFactsSource's check (Mise's "choose a
// nonland card name"): the printed spelling of name when it is the name of
// a card, or of a face of one judged by that face's own type line (CR
// 201.4b-d), that is not a land.
func (col *Collection) NonlandCardName(name string) (string, bool) {
	canonical, fields, ok := col.namedFace(name)
	if !ok || slices.Contains(fields, "Land") {
		return "", false
	}
	return canonical, true
}
