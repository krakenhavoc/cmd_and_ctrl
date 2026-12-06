package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Across the Multiverse — Enchantment {2}{R} (Unknown Event, S82 GAP7 f272, #6479):
//
//	"Nontoken creatures you control which aren't from the MOM main set get
//	 +1/+0 and gain haste. (This includes Multiverse Legends, playtest cards,
//	 cards from Mystery Booster, and anything else not from the MOM main set.)"
//
// Two statics over one set of creatures, re-read on every layer pass: a
// nontoken creature its controller controls whose printing is not from March
// of the Machine (Scryfall code "mom", S7-10's printing facts, ADR 0192). A
// creature with no printing on record is not from MOM, as the reminder says
// of anything else.
//
// No simplification.
func init() {
	applies := func(target *game.Card, _ *game.Game, source *game.Card) bool {
		return target.IsCreature() && !effects.IsToken(*target) &&
			target.Controller == source.Controller && !target.PrintedInSet("mom")
	}
	effects.Register(effects.Spec{
		OracleID:     "9be8dc4a-6169-45ea-a5fb-5dd18704efb9",
		Name:         "Across the Multiverse",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			{
				Label:     "Nontoken creatures you control which aren't from the MOM main set get +1/+0.",
				Layer:     game.Layer7PT,
				SubLayer:  game.SubLayer7C_Modify,
				AppliesTo: applies,
				Apply:     effects.PumpBy(1, 0),
			},
			effects.KeywordGrant(applies, "haste"),
		},
	})
}
