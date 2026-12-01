package deck

import (
	"sort"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// random_name_pool.go — the pool Discord, Lord of Disharmony chooses "a random
// nonland Magic card name" from (game.CatalogNonlandCardNames; ADR 0099's
// 2026-11-30 amendment). The owner's decision: every nonland card the C2
// catalog implements, so the copy it lets a player cast is always a card the
// engine can cast.
//
// One entry per name a player could choose (CR 201.4b-d) that names a spell
// the copy can be cast as: a one-faced card's name; each half of a split card;
// each face of an adventure or modal double-faced card; and only the front of
// any other multi-face card (a transformed or flipped face is never cast). A
// face whose type line is a land's is left out.

// splitLike are the layouts whose every face is castable on its own.
var splitLike = map[string]bool{"split": true, "aftermath": true, "adventure": true, "modal_dfc": true}

// CatalogNonlandCardNames is the pool, sorted and without duplicates, read
// from the index at call time.
func (col *Collection) CatalogNonlandCardNames() []string {
	if col == nil || col.idx == nil || game.IsCatalogCard == nil {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	add := func(name, typeLine string) {
		name = strings.TrimSpace(name)
		if name == "" || strings.Contains(typeLine, "Land") || seen[name] {
			return
		}
		seen[name] = true
		out = append(out, name)
	}
	col.idx.EachOracle(func(c cards.Card, _ int) {
		if !collectible(c) || !game.IsCatalogCard(c.OracleID.String()) {
			return
		}
		switch {
		case len(c.CardFaces) == 0:
			add(c.Name, c.TypeLine)
		case splitLike[c.Layout]:
			for _, f := range c.CardFaces {
				add(f.Name, f.TypeLine)
			}
		default:
			add(c.CardFaces[0].Name, c.CardFaces[0].TypeLine)
		}
	})
	sort.Strings(out)
	return out
}
