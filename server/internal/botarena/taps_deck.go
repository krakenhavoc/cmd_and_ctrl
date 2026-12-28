package botarena

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TapsDeckID is the arena deck id of TapsBattleDeck: `--decks taps-battle`.
// Synthetic, so it needs no Scryfall dump.
const TapsDeckID = "taps-battle"

// TapsBattleDeck is BattleDeck in red, white and blue with four each of four
// instants that only tap creatures, for #9479's arena measurement of
// PriceTapSpells: Pressure Point, Repel the Darkness, Hithlain Knots and
// Downpour. They take the place of the eight Lightning Bolts, four Bears and
// four Wurms, and two lands of every three make a second colour. No built-in
// deck holds any of the four. Dealt by oracle ID so the catalog gives them
// their abilities.
func TapsBattleDeck(owner uuid.UUID) []game.Card {
	drop := map[string]int{"Bear": 4, "Wurm": 4, "Lightning Bolt": 8}
	duals := []struct{ name, typeLine string }{
		{"Plateau", "Land — Mountain Plains"},
		{"Volcanic Island", "Land — Island Mountain"},
		{"Mountain", "Basic Land — Mountain"},
	}
	var out []game.Card
	lands := 0
	for _, c := range BattleDeck(owner) {
		if drop[c.Name] > 0 {
			drop[c.Name]--
			continue
		}
		if c.Name == "Mountain" {
			d := duals[lands%len(duals)]
			lands++
			c.Name, c.TypeLine = d.name, d.typeLine
		}
		out = append(out, c)
	}
	for _, card := range []struct{ name, oracle, cost, color string }{
		{"Pressure Point", "d4bbdd0c-e578-49ed-b2f7-b1decb04ee87", "{1}{W}", "W"},
		{"Repel the Darkness", "47f5ea79-2bf2-4e17-9c6d-e1cbcd9d30d1", "{2}{W}", "W"},
		{"Hithlain Knots", "2c80fc55-86a0-403e-82ce-09ee03095d8a", "{1}{U}", "U"},
		{"Downpour", "78eb5fb1-cb91-4300-9056-4225a416aec0", "{1}{U}", "U"},
	} {
		for i := 0; i < 4; i++ {
			c := game.NewCard(card.name, owner)
			c.OracleID, c.TypeLine, c.ManaCost, c.Colors = card.oracle, "Instant", card.cost, []string{card.color}
			out = append(out, c)
		}
	}
	return out
}
