package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sunken City — Enchantment {U}{U} (The Dark, S82 OLD b859, #5638):
//
//	"At the beginning of your upkeep, sacrifice this enchantment unless you pay {U}{U}.
//	 Blue creatures get +1/+1."
//
// The upkeep tax is the standard pay-or-sacrifice prompt (CR 118.12a). The anthem is layer 7c and reads
// colour through the layered view, so a creature made blue is pumped and one made another colour is not;
// it applies to every blue creature, whoever controls it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "17841133-c526-42a3-a1d2-a874e9bb7138",
		Name:         "Sunken City",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{effects.UpkeepSacrificeUnlessYouPay("Sunken City", "{U}{U}")},
		Static: []game.StaticAbility{
			effects.B16Anthem(func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.IsCreature() && target.HasColor(source.TextColor("U"))
			}, 1, 1),
		},
	})
}
