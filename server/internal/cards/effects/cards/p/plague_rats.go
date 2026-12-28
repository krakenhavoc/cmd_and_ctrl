package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Plague Rats — Creature — Rat {2}{B}, */* (Limited Edition Alpha, S82 OLD batch
// 904, #5642):
//
//	"Plague Rats's power and toughness are each equal to the number of creatures
//	 named Plague Rats on the battlefield."
//
// A characteristic-defining ability (CR 604.3, 613.4a), Beast of Burden's shape
// counting every creature on the battlefield, whoever controls it, whose name as
// it stands now is Plague Rats (a copy of one counts). It counts itself.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "16cf1cf9-6900-406c-a5b4-0e5750f530e0",
		Name:         "Plague Rats",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label:     "Plague Rats's power and toughness are each equal to the number of creatures named Plague Rats on the battlefield.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7A_CDA,
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				n := 0
				for _, p := range g.Battlefield.Cards {
					if !g.SeesForEffect(source.Controller, &p) {
						continue
					}
					if p.IsCreature() && game.PermanentHasName(p, "Plague Rats") {
						n++
					}
				}
				c.Power = n
				c.Toughness = n
			},
		}},
	})
}
