package botarena

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CyclingDeckID is the arena deck id of CyclingBattleDeck: `--decks
// cycling-battle`. Synthetic, so it needs no Scryfall dump.
const CyclingDeckID = "cycling-battle"

// CyclingBattleDeck is BattleDeck in red, white and green with four each of
// four cards whose own cycle trigger targets or pays {X}, for #8753's arena
// measurement of PriceCycledPayoffs: Webstrike Elite, Decree of Justice,
// Deem Worthy and Solar Blast. They take the place of the eight Lightning
// Bolts, four Bears and four Wurms, two lands of every three make a second
// colour, and the Ogres are artifact creatures so that Webstrike Elite has
// something to destroy. No built-in deck holds any of the four.
// Dealt by oracle ID so the catalog gives them their abilities.
func CyclingBattleDeck(owner uuid.UUID) []game.Card {
	drop := map[string]int{"Bear": 4, "Wurm": 4, "Lightning Bolt": 8}
	duals := []struct{ name, typeLine string }{
		{"Plateau", "Land — Mountain Plains"},
		{"Taiga", "Land — Mountain Forest"},
		{"Mountain", "Basic Land — Mountain"},
	}
	var out []game.Card
	lands := 0
	for _, c := range BattleDeck(owner) {
		if drop[c.Name] > 0 {
			drop[c.Name]--
			continue
		}
		switch c.Name {
		case "Mountain":
			d := duals[lands%len(duals)]
			lands++
			c.Name, c.TypeLine = d.name, d.typeLine
		case "Ogre":
			c.TypeLine, c.ManaCost = "Artifact Creature — Ogre", "{4}"
		}
		out = append(out, c)
	}
	for _, card := range []game.Card{
		{Name: "Webstrike Elite", OracleID: oracleWebstrikeElite, TypeLine: "Creature — Insect Archer", ManaCost: "{G}{G}", Colors: []string{"G"}, Power: 3, Toughness: 3, Keywords: []string{"reach"}},
		{Name: "Decree of Justice", OracleID: oracleDecreeOfJustice, TypeLine: "Sorcery", ManaCost: "{X}{X}{2}{W}{W}", Colors: []string{"W"}},
		{Name: "Deem Worthy", OracleID: oracleDeemWorthy, TypeLine: "Instant", ManaCost: "{4}{R}", Colors: []string{"R"}},
		{Name: "Solar Blast", OracleID: oracleSolarBlast, TypeLine: "Instant", ManaCost: "{3}{R}", Colors: []string{"R"}},
	} {
		for i := 0; i < 4; i++ {
			c := game.NewCard(card.Name, owner)
			c.OracleID, c.TypeLine, c.ManaCost, c.Colors = card.OracleID, card.TypeLine, card.ManaCost, card.Colors
			c.Power, c.Toughness, c.Keywords = card.Power, card.Toughness, card.Keywords
			out = append(out, c)
		}
	}
	return out
}

const (
	oracleWebstrikeElite  = "48a1d55e-0b71-4724-ab2a-6d2c87e86b5b"
	oracleDecreeOfJustice = "67a98359-6f02-4556-ad47-c01b643686d6"
	oracleDeemWorthy      = "008c92bc-3022-4d34-aa04-584576ff8f8e"
	oracleSolarBlast      = "ece3e379-c586-48bd-8742-472b5deccc35"
)
