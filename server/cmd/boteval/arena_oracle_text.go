package main

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/deck"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// installOracleText is #7942: the live server answers game.OracleRulesText
// from its card database (cmd/server's main), and `boteval arena
// --oracle-text` answers it from the dump the arena loaded, through the
// same deck.Collection reader. Without it every reading of a spell's
// Oracle text sees nothing and takes its safe branch: smart auto-pass's
// #7334, #7357, #7396 and #7540 keep stops a live table drops, and the
// engine's text reads (RulesTextOf) differ from the server's.
func installOracleText(idx *cards.Index) {
	game.OracleRulesText = deck.NewCollection(idx).OracleRulesText
}
