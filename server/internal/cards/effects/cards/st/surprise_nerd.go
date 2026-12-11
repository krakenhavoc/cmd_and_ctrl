package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Surprise, Nerd! — Enchantment {4}{B} (Unknown Event playtest, S9-21 #6479):
//
//	"Flash
//	 If a creature would get + some amount of power or toughness until end
//	 of turn, instead it gets - that amount of power or toughness."
//
// The replacement is game.CardDef.InvertsUntilEndOfTurnPumps, applied as an
// until-end-of-turn layer-7c effect is created (game/inverted_pumps.go): a
// Giant Growth gives -3/-3, an Overrun -3/-3 to each creature (trample is
// still granted), and only the positive half of +2/-1 turns. A static anthem,
// a perpetual change or a counter is not an until-end-of-turn effect and is
// untouched, and a pump made before Surprise, Nerd! arrived stays a pump.
// Flash is the printed keyword.
//
// No simplifications.
func init() {
	effects.Register(effects.Spec{
		OracleID:                   "9e92ea55-7c9b-4b3d-b579-d3a76259c74a",
		Name:                       "Surprise, Nerd!",
		Purpose:                    game.Purpose{Answers: game.AnswerRemove},
		Completeness:               effects.CompletenessFull,
		InvertsUntilEndOfTurnPumps: true,
	})
}
