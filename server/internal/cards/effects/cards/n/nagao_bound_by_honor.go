package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Nagao, Bound by Honor — Legendary Creature — Human Samurai {3}{W}, 3/3
// (Champions of Kamigawa, S82 OLD gap batch d114, #5603):
//
//	"Bushido 1
//	 Whenever Nagao attacks, Samurai creatures you control get +1/+1 until end
//	 of turn."
//
// Bushido 1 is the shared keyword trigger (CR 702.45a). The attack trigger is
// Soltari Champion's with Samurai in place of "other": Nagao is a Samurai, so he
// is pumped too. The creatures are those you control as it resolves (CR 611.2c);
// a changeling counts.
//
// No simplification.
func init() {
	const label = "Nagao, Bound by Honor — Samurai creatures you control get +1/+1 until end of turn"
	effects.Register(effects.Spec{
		OracleID:     "6207ec81-342a-49e4-ae07-426397eef0ec",
		Name:         "Nagao, Bound by Honor",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Bushido(1, "Nagao, Bound by Honor"),
			effects.WheneverThisAttacks(label, func(g *game.Game, item *game.StackItem) error {
				return effects.BoostUntilEOT{
					Match: effects.And(effects.Creature(), effects.YouControl(), effects.OfCreatureType("Samurai")), Power: 1, Toughness: 1,
					Label: label,
				}.Apply(effects.NewContext(g, item))
			}),
		},
	})
}
