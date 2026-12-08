package deck

import (
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// catalog_card_pool.go — game.CatalogCardPoolSource over the card index (S82
// GAP7 seam S7-17, #6479): the pool "conjure a random creature card with mana
// value X" draws from. The owner's answer to Q2 (2026-12-02) is the C2
// catalog, as for Discord, Lord of Disharmony (random_name_pool.go): every
// collectible card the catalog implements, so the conjured card can be
// played.
//
// The facts are cached per index load: building them reads every catalog
// card through toGameCard once, and a random conjure only filters the cached
// rows and builds the one template it picks.

var _ game.CatalogCardPoolSource = (*Collection)(nil)

type catalogPoolCache struct {
	mu      sync.Mutex
	builtAt time.Time
	facts   []game.CatalogCardFacts
}

// catalogPools holds one cache per collection, so the Collection struct
// keeps its fields.
var catalogPools sync.Map // *Collection → *catalogPoolCache

// CatalogCardFacts lists every collectible catalog card's facts, sorted by
// oracle ID.
func (col *Collection) CatalogCardFacts() []game.CatalogCardFacts {
	if col == nil || col.idx == nil || game.IsCatalogCard == nil {
		return nil
	}
	v, _ := catalogPools.LoadOrStore(col, &catalogPoolCache{})
	cache := v.(*catalogPoolCache)
	cache.mu.Lock()
	defer cache.mu.Unlock()
	loaded := col.idx.LoadedAt()
	if cache.facts != nil && cache.builtAt.Equal(loaded) {
		return cache.facts
	}
	facts := []game.CatalogCardFacts{}
	var makers []cards.Card // read after EachOracle: it holds the index lock
	col.idx.EachOracle(func(c cards.Card, _ int) {
		if !collectible(c) || !game.IsCatalogCard(c.OracleID.String()) {
			return
		}
		facts = append(facts, catalogCardFactsOf(c))
		if len(c.TokenParts) > 0 {
			makers = append(makers, c)
		}
	})
	// S10-11: the printed tokens each card can create (The Traveling
	// Postman's "one that creates a token other than a copy").
	tokens := make(map[string][]game.PrintedToken, len(makers))
	for _, c := range makers {
		tokens[c.OracleID.String()] = col.tokensOf(c)
	}
	for i := range facts {
		facts[i].Tokens = tokens[facts[i].OracleID]
	}
	sort.Slice(facts, func(i, j int) bool { return facts[i].OracleID < facts[j].OracleID })
	cache.facts, cache.builtAt = facts, loaded
	return facts
}

// CatalogCardTemplate is the printed template of the collectible catalog
// card with this oracle ID.
func (col *Collection) CatalogCardTemplate(oracleID string) (game.Card, bool) {
	if col == nil || col.idx == nil || game.IsCatalogCard == nil || !game.IsCatalogCard(oracleID) {
		return game.Card{}, false
	}
	id, err := uuid.Parse(oracleID)
	if err != nil {
		return game.Card{}, false
	}
	c, ok := col.idx.FindByOracleID(id)
	if !ok || !collectible(c) {
		return game.Card{}, false
	}
	return toGameCard(c, false), true
}

// catalogCardFactsOf is the facts of one catalog card: the template's, plus
// what only the index record holds (S82 GAP8 seam S8-03, #6479): the formats
// it is legal or restricted in, the set it was first printed in and the
// game-changer flag.
func catalogCardFactsOf(c cards.Card) game.CatalogCardFacts {
	f := game.FactsOfCatalogCard(toGameCard(c, false))
	for format, status := range c.Legalities {
		if status == "legal" || status == "restricted" {
			f.Legal = append(f.Legal, format)
		}
	}
	sort.Strings(f.Legal)
	f.OriginalSet = c.OriginalSetCode
	f.Sets = c.PrintedInSets
	f.GameChanger = c.GameChanger
	return f
}
