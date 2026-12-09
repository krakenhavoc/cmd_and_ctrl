package effectstest

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_seam10_11.go — S82 seam S10-11 (#6479): the fake oracle-text reader
// also answers a token printing's facts, keyed by its Scryfall ID in the same
// map (game.TokenPrintingFactsSource).

var _ game.TokenPrintingFactsSource = FakeOracleFacts(nil)

// TokenPrintingFacts reads the text stored under a token printing's ID.
func (f FakeOracleFacts) TokenPrintingFacts(scryfallID string) (game.OracleFacts, bool) {
	return f.OracleFacts(scryfallID, -1)
}
