package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Thousand-legged Kami — Creature — Spirit {6}{G}{G}, 6/6 (Champions of
// Kamigawa, #5603): "Soulshift 7".
func init() {
	effects.ChkB1Soulshifter("2f3bd1fc-387e-41b7-b19b-62dd9fbe2d10", "Thousand-legged Kami", 7)
}
