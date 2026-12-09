package effectstest

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam11_02_pool.go — S82 GAP11 seam S11-02 (#6479): the catalog's card
// pool cut to the cards a test names, for the cards that become a catalog
// card by oracle ID (Transcantation, Banned Eldraine Card).

// Seam1102CardPool is game.CatalogCardPool over a fixed list of templates.
type Seam1102CardPool struct{ Cards []game.Card }

func (p Seam1102CardPool) CatalogCardFacts() []game.CatalogCardFacts {
	var out []game.CatalogCardFacts
	for _, c := range p.Cards {
		out = append(out, game.FactsOfCatalogCard(c))
	}
	return out
}

func (p Seam1102CardPool) CatalogCardTemplate(oracleID string) (game.Card, bool) {
	for _, c := range p.Cards {
		if c.OracleID == oracleID {
			return c, true
		}
	}
	return game.Card{}, false
}

// WithSeam1102CardPool installs a pool of `cards` for the test.
func WithSeam1102CardPool(t *testing.T, cards ...game.Card) {
	t.Helper()
	prev := game.CatalogCardPool
	game.CatalogCardPool = Seam1102CardPool{Cards: cards}
	t.Cleanup(func() { game.CatalogCardPool = prev })
}
