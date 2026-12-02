package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ent-Draught Basin — Artifact {2} (The Lord of the Rings: Tales of Middle-earth, S82 OLD d129, #5472):
//
//	"{X}, {T}: Put a +1/+1 counter on target creature with power X.
//	 Activate only as a sorcery."
//
// The target's "power X" reads the X announced with the activation, before the
// target is chosen (CR 602.2b, 601.2c) and again as it resolves (CR 608.2b):
// exactly X, not "X or less" (#6122).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "02acf8b2-6108-4496-9803-7199ca7e199a",
		Name:         "Ent-Draught Basin",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:        "{X}, {T}: Put a +1/+1 counter on target creature with power X. Activate only as a sorcery.",
			Cost:         effects.Plus(effects.ManaCost("{X}"), effects.TapCost()),
			Targets:      effects.TargetCreature("target creature with power X").WithPowerEqualsX(),
			SorcerySpeed: true,
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.PutPlusOneCounterOnTheTarget(effects.NewContext(g, item))
			},
		}},
	})
}
