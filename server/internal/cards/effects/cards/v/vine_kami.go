package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Vine Kami — Creature — Spirit {6}{G}, 4/4 (Champions of Kamigawa, #5603):
// "Menace; Soulshift 6".
func init() {
	effects.ChkB1Soulshifter("e77923b9-7c72-4cc3-96dd-084908593a98", "Vine Kami", 6, "menace")
}
