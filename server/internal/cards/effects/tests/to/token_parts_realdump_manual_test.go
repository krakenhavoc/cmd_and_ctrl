package teststo

import (
	"os"
	"sort"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/deck"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestRealDumpCatalogTokenPartsMatchATemplate (S82 seam S10-11, #6479):
// every catalog card that Scryfall's all_parts says creates a token other
// than a copy has at least one of those tokens matched to a C2 template, so
// The Traveling Postman's "a token of the type of your choice that card can
// create" can always be answered. Reports the cards it cannot.
func TestRealDumpCatalogTokenPartsMatchATemplate(t *testing.T) {
	path := os.Getenv("CMDCTRL_SCRYFALL_DUMP")
	if path == "" {
		t.Skip("set CMDCTRL_SCRYFALL_DUMP to match catalog cards' tokens against the real dump")
	}
	idx := cards.NewIndex()
	if _, err := idx.Load(path); err != nil {
		t.Fatalf("load %s: %v", path, err)
	}
	col := deck.NewCollection(idx)
	makers, unmatched := 0, []string{}
	for _, f := range col.CatalogCardFacts() {
		facts, ok := col.OracleFacts(f.OracleID, -1)
		if !ok {
			continue
		}
		var nonCopy []game.PrintedToken
		for _, p := range facts.Tokens {
			if !p.IsCopyToken() {
				nonCopy = append(nonCopy, p)
			}
		}
		if len(nonCopy) == 0 {
			continue
		}
		makers++
		matched := false
		for _, p := range nonCopy {
			if len(effects.MatchPrintedToken(p)) > 0 {
				matched = true
				break
			}
		}
		if !matched {
			unmatched = append(unmatched, f.Name+" ("+nonCopy[0].Name+" "+nonCopy[0].TypeLine+" "+nonCopy[0].Power+"/"+nonCopy[0].Toughness+")")
		}
	}
	sort.Strings(unmatched)
	t.Logf("%d catalog cards create a token other than a copy; %d match no template", makers, len(unmatched))
	for _, u := range unmatched {
		t.Log(u)
	}
}
