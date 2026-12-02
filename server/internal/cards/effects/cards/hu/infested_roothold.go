package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Infested Roothold — Creature — Wall {4}{G}, 0/3 (Darksteel, S82 OLD, #5605):
//
//	"Defender (This creature can't attack.)
//	 Protection from artifacts
//	 Whenever an opponent casts an artifact spell, you may create a 1/1 green
//	 Insect creature token."
//
// Defender and protection are printed keywords. Citanul Druid's trigger on an
// opponent's artifact spell, optional as it resolves (CR 603.5).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "86ebaaf1-82eb-439e-bfca-68521ca199eb",
		Name:            "Infested Roothold",
		Completeness:    effects.CompletenessFull,
		Purpose:         game.Purpose{Tokens: 1, CreatureTokens: 1},
		PrintedKeywords: []string{"defender", "protection from artifacts"},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.On(game.EventCast, effects.AnOpponentCast(effects.Artifact()), "Infested Roothold — you may create a 1/1 green Insect creature token",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 green Insect"), N: 1})),
				"Infested Roothold — create a 1/1 green Insect?"),
		},
	})
}
