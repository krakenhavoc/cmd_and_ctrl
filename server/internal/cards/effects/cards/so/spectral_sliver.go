package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Spectral Sliver — Creature — Sliver {2}{B}, 2/2 (Legions, #5609):
//
//	"All Sliver creatures have "{2}: This creature gets +1/+1 until end of
//	 turn.""
//
// Armor Sliver's granted pump with a +1/+1 bonus: every Sliver at the
// table, yours or not, gets the ability, and only its controller can pay.
//
// No simplification.
const spectralSliverGrant = "spectral-sliver/pump"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "b08d4381-1a75-4c59-9551-b3133f7495a3",
		Name:         "Spectral Sliver",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: spectralSliverGrant,
			Activated: []effects.ActivatedAbility{{
				Label:   "{2}: This creature gets +1/+1 until end of turn",
				Purpose: game.Purpose{Answers: game.AnswerPump, Pump: &game.Pump{Power: 1, Toughness: 1}},
				Cost:    effects.ManaCost("{2}"),
				Effect:  effects.ThisGetsUntilEndOfTurn(1, 1, "Spectral Sliver — +1/+1 until end of turn"),
			}},
			Text: "{2}: This creature gets +1/+1 until end of turn.",
		}},
		Static: []game.StaticAbility{
			effects.TribalAbilityGrant(effects.TribeFilter{Tribes: []string{"Sliver"}}, spectralSliverGrant),
		},
	})
}
