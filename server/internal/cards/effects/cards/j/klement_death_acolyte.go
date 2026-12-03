package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Klement, Death Acolyte — Legendary Creature — Tiefling Cleric {1}{W}{B}, 3/3
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f140, #6479), a specialized
// Klement, Novice Acolyte (S7-07):
//
//	"When this creature specializes, create two 2/2 black Zombie creature
//	 tokens."
func init() {
	effects.Register(effects.Spec{
		OracleID:     "efee1083-77c9-4c55-9676-b2f2a6507c1f",
		Name:         "Klement, Death Acolyte",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisSpecializes("Klement, Death Acolyte — create two 2/2 black Zombie creature tokens",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("2/2 black Zombie"), N: 2})),
		},
	})
}
