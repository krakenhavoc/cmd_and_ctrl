package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Longhorn Firebeast — Creature — Elemental Ox Beast {2}{R}, 3/2 (Torment, S82 gap
// d004, #5612):
//
//	"When this creature enters, any opponent may have it deal 5 damage to them. If a
//	 player does, sacrifice this creature."
//
// Vexing Devil's offer at five damage.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c6ca1f21-3aaf-4a5e-938e-7daed67a9d6e",
		Name:         "Longhorn Firebeast",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Longhorn Firebeast — any opponent may have it deal 5 damage to them; if a player does, sacrifice it",
				func(g *game.Game, item *game.StackItem) error {
					return effects.AnyPlayerPays{
						Pay:          effects.DamagePayment(5),
						Opponents:    true,
						Question:     "Longhorn Firebeast — have it deal 5 damage to you? (if you do, it is sacrificed)",
						AcceptLabel:  "Take 5 damage",
						DeclineLabel: "Don't",
						Then:         longhornFirebeastTaken,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// longhornFirebeastTaken is "if a player does, sacrifice this creature", keyed:
// the asking item carries the Firebeast's object (CR 400.7). An on-disk key.
var longhornFirebeastTaken = effects.AnyPlayerConsequences("any-player/s82-old-d004-longhorn-firebeast-sacrifice",
	func(ctx *effects.Context, _ game.AnyPlayerAnswer) error { return effects.SacrificeThisIfStillHere(ctx) }, nil, nil)
