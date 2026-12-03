package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Shiv — Plane — Dominaria (Planechase Anthology):
//
//	"All creatures have "{R}: This creature gets +1/+0 until end of turn."
//	 Whenever chaos ensues, create a 5/5 red Dragon creature token with
//	 flying."
//
// The firebreathing row is a granted bundle (ADR 0093), so a creature that
// has it keeps it only while the plane is face up.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "70edae19-e278-401d-9772-508bd66320a6",
		Name:         "Shiv",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:       shivFirebreathing,
			Activated: []effects.ActivatedAbility{effects.SelfPumpRow("This creature", "{R}", 1, 0)},
			Text:      "{R}: This creature gets +1/+0 until end of turn.",
		}},
		Static: []game.StaticAbility{
			effects.Labelled(effects.GrantAbilities(func(target *game.Card, _ *game.Game, _ *game.Card) bool { return target.IsCreature() }, shivFirebreathing),
				`All creatures have "{R}: This creature gets +1/+0 until end of turn."`),
		},
		Triggered: []game.TriggeredAbility{
			effects.WheneverChaosEnsues("Shiv — create a 5/5 red Dragon creature token with flying",
				effects.Do(effects.CreateToken{Template: effects.B14RedDragonToken(5), N: 1})),
		},
	})
}

const shivFirebreathing = "shiv/firebreathing"
