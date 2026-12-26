package main

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/deck"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// installPlanarCards is `boteval arena --planechase`: the live server
// answers game.PlanarCards from its card database (cmd/server's main,
// ADR 0216 §2), and the arena answers it from the dump it loaded,
// through the same deck.Collection reader.
func installPlanarCards(idx *cards.Index) {
	game.PlanarCards = deck.NewCollection(idx)
}

// installSchemeCards is `boteval arena --archenemy`: game.SchemeCards
// from the dump, through the same deck.Collection reader cmd/server's
// main installs (ADR 0231 §3).
func installSchemeCards(idx *cards.Index) {
	game.SchemeCards = deck.NewCollection(idx)
}
