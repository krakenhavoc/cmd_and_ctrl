package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gale, Holy Conduit — Legendary Creature — Human Wizard {3}{W}{U}, 4/5
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f085, #6479):
//
//	"Whenever you cast an instant or sorcery spell, create a 1/1 white Pegasus
//	 creature token with flying."
//
// A cast trigger over instants and sorceries (Balmor's) that makes the
// table's 1/1 white Pegasus with flying.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8f788db4-21a0-4bb2-a162-bb4efe8e4a13",
		Name:         "Gale, Holy Conduit",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.WheneverYouCast(effects.Or(effects.Instant(), effects.Sorcery()), "Gale, Holy Conduit — create a 1/1 white Pegasus creature token with flying",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 white Pegasus with flying"), N: 1})),
				// #6696: what each such cast gives.
				game.Purpose{Fires: game.FiresYouCast, CastSpells: game.CastPayoffInstantOrSorcery, Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 1, CreatureTokenToughness: 1, CreatureTokenKeywords: "flying"}),
		},
	})
}
