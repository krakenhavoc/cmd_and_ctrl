package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f055_helpers.go — shared shapes of the GAP7 batch f055 cards
// (#6479). A file of its own, so concurrent batches never collide.

// Devotion to a Khan clan (Unknown Event, the Devoted cycle): "Each {W}, {B}
// or {G} in the mana costs of permanents you control counts toward your
// devotion to Abzan", and so on. The colors are the clan's three
// (DevotionToColors, the Theros gods' count over several colors).
var (
	devotionAbzanColors = []string{"W", "B", "G"}
	devotionJeskaiColor = []string{"U", "R", "W"}
	devotionMarduColors = []string{"R", "W", "B"}
	devotionSultaiColor = []string{"U", "B", "G"}
	devotionTemurColors = []string{"G", "U", "R"}
)

// DevotionToAbzan, DevotionToJeskai, DevotionToMardu, DevotionToSultai and
// DevotionToTemur are the controller's devotion to each clan's colors, counted
// as the ability resolves or is activated.
func DevotionToAbzan(g *game.Game, you uuid.UUID) int {
	return DevotionToColors(g, you, devotionAbzanColors...)
}
func DevotionToJeskai(g *game.Game, you uuid.UUID) int {
	return DevotionToColors(g, you, devotionJeskaiColor...)
}
func DevotionToMardu(g *game.Game, you uuid.UUID) int {
	return DevotionToColors(g, you, devotionMarduColors...)
}
func DevotionToSultai(g *game.Game, you uuid.UUID) int {
	return DevotionToColors(g, you, devotionSultaiColor...)
}
func DevotionToTemur(g *game.Game, you uuid.UUID) int {
	return DevotionToColors(g, you, devotionTemurColors...)
}

// CarnivalOfSoulsToken is a token that is Carnival of Souls: the card's name
// and type with its oracle ID, so its triggered ability comes with it
// (Davvol's Birthdaymobile; the token Contested Game Ball is made the same
// way).
func CarnivalOfSoulsToken() game.Card {
	return game.Card{
		Name:     "Carnival of Souls",
		TypeLine: "Token Enchantment",
		OracleID: "95b10ca7-7360-4da5-bd93-686ae3051833",
	}
}

// ElfDiedOrSoldierEnteredThisTurn is the condition of Davvol's Birthdaymobile's
// discount: any player's Elf died this turn, or a Soldier entered the
// battlefield under any player this turn. Both are read from the turn's
// tallies, taken as the objects died and entered. The two words are read
// through source, the spell whose text names them (CR 612.2).
func ElfDiedOrSoldierEnteredThisTurn(g *game.Game, source *game.Card) bool {
	elf, soldier := source.TextSubtype("Elf"), source.TextSubtype("Soldier")
	for _, p := range g.Seats {
		if g.DiedWithSubtypeThisTurn(p.ID, elf) > 0 || g.EnteredWithSubtypeThisTurn(p.ID, soldier) > 0 {
			return true
		}
	}
	return false
}
