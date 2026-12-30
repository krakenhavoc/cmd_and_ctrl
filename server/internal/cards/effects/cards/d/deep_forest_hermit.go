package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Deep Forest Hermit — Creature — Elf Druid {3}{G}{G}, 1/1:
//
//	"Vanishing 3 (This creature enters with three time counters on it.
//	 At the beginning of your upkeep, remove a time counter from it.
//	 When the last is removed, sacrifice it.)
//	 When this creature enters, create four 1/1 green Squirrel creature
//	 tokens.
//	 Squirrels you control get +1/+1."
//
// Vanishing is cmdr2B17Vanishing*: the entry counters are a
// replacement, the upkeep removal and the last-counter sacrifice are
// two triggers (CR 702.63a). The Hermit is itself not a Squirrel.
//
// The anthem reads only which creatures are Squirrels you control, never
// the Hermit's time counters, so it declares ReadsCreaturesOnly: the
// trigger-order check then reads vanishing's upkeep removal beside
// another trigger (#10216).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "80e9a42e-f4f4-4bfc-91a2-ad124737dca2",
		Name:         "Deep Forest Hermit",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 4, CreatureTokens: 4, CreatureTokenPower: 1, CreatureTokenToughness: 1},
		Replacements: []game.ReplacementEffect{effects.Cmdr2B17VanishingEntry(3)},
		Triggered: append(effects.Cmdr2B17VanishingTriggers(),
			effects.WhenThisEnters("Deep Forest Hermit — create four 1/1 green Squirrel creature tokens",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 green Squirrel"), N: 4}))),
		Static: []game.StaticAbility{squirrelAnthem()},
	})
}

func squirrelAnthem() game.StaticAbility {
	st := effects.TribalAnthem(effects.TribeFilter{Tribes: []string{"Squirrel"}, YoursOnly: true}, 1, 1)
	st.ReadsCreaturesOnly = true
	return st
}
