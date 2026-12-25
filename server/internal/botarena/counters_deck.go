package botarena

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CountersDeckID is the arena deck id of CountersBattleDeck: `--decks
// counters-battle`. Synthetic, so it needs no Scryfall dump.
const CountersDeckID = "counters-battle"

// CountersBattleDeck is BattleDeck in red and green with eight Gift of
// the Viper ("Put a +1/+1 counter, a reach counter, and a deathtouch
// counter on target creature. Untap it."), for #8250's arena measurement
// of PriceLastingPumps. They and ten Forests take the place of four Bears,
// four Lightning Bolts and ten Mountains; the Ogres turn green so that
// both colours have creatures. No curated deck holds the card. Dealt by
// oracle ID so the catalog gives it its effect.
func CountersBattleDeck(owner uuid.UUID) []game.Card {
	drop := map[string]int{"Bear": 4, "Lightning Bolt": 4, "Mountain": 10}
	var out []game.Card
	for _, c := range BattleDeck(owner) {
		if drop[c.Name] > 0 {
			drop[c.Name]--
			continue
		}
		if c.Name == "Ogre" {
			c.ManaCost, c.Colors = "{3}{G}", []string{"G"}
		}
		out = append(out, c)
	}
	for i := 0; i < 8; i++ {
		c := game.NewCard("Gift of the Viper", owner)
		c.OracleID, c.TypeLine, c.ManaCost, c.Colors = oracleGiftOfTheViper, "Instant", "{G}", []string{"G"}
		out = append(out, c)
	}
	for i := 0; i < 10; i++ {
		c := game.NewCard("Forest", owner)
		c.TypeLine = "Basic Land — Forest"
		out = append(out, c)
	}
	return out
}

const oracleGiftOfTheViper = "7b1a59db-0ffc-490b-a881-c8192f3747db"
