package coverage

import (
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// self_defined_tokens_test.go — S82 seam S8-36 (#6479, owner answer Q18
// (a)): a token no printed token card stands behind is allowed only when
// the card that makes it describes it in its own text. Every entry of
// effects.SelfDefinedTokens must name a card the dump has, and that card's
// Oracle text must name the token.
func TestSelfDefinedTokensAreDefinedByTheirCard(t *testing.T) {
	if len(effects.SelfDefinedTokens) == 0 {
		t.Fatal("no self-defined tokens are registered; the catalog is not linked")
	}
	path := os.Getenv("CMDCTRL_SCRYFALL_DUMP")
	if path == "" {
		t.Skip("CMDCTRL_SCRYFALL_DUMP unset; the self-defined tokens are checked against the dump nightly")
	}
	idx := cards.NewIndex()
	if _, err := idx.Load(path); err != nil {
		t.Fatal(err)
	}
	for key, definedBy := range effects.SelfDefinedTokens {
		name := key
		if row, ok := effects.TokenTable[key]; ok {
			name = row.Name
		}
		id, err := uuid.Parse(definedBy)
		if err != nil {
			t.Errorf("%q: defining oracle ID %q is not a UUID", key, definedBy)
			continue
		}
		c, ok := idx.FindByOracleID(id)
		if !ok {
			t.Errorf("%q: the defining card %s is not in the dump", key, definedBy)
			continue
		}
		text := c.OracleText
		for _, f := range c.CardFaces {
			text += "\n" + f.OracleText
		}
		if !strings.Contains(strings.ToLower(text), strings.ToLower(name)) {
			t.Errorf("%q: %s's text does not name a %q token", key, c.Name, name)
		}
	}
}
