package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Snowfall — Enchantment {2}{U} (Ice Age, #5636):
//
//	"Cumulative upkeep {U}
//	 Whenever an Island is tapped for mana, its controller may add an
//	 additional {U}. If that Island is snow, its controller may add an
//	 additional {U}{U} instead. Spend this mana only to pay cumulative
//	 upkeep costs."
//
// The second ability is a triggered mana ability (CR 605.1b) of any
// player's Island, read through the layers on the tapped permanent (an
// Island made one by an effect counts) and through Snowfall's own text
// (a text-changing effect reaches the word, CR 612.2), adding to the pool of the player
// the Island's mana went to. It is a "may" (ManaTrigger.Optional, ADR 0074
// amendment 2026-11-30): a manual tap asks, and the auto-tapper declines.
// The mana it adds carries ManaRestrictCumulativeUpkeep (CR 106.6), so it
// can pay only a cumulative upkeep cost, Snowfall's own or another's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5ffed544-1656-4753-ac8f-ad8fb4442c7f",
		Name:         "Snowfall",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.CumulativeUpkeep("Snowfall — cumulative upkeep {U}", "{U}"),
		},
		ManaTriggers: []game.ManaTrigger{{
			Label: "Snowfall — add an additional {U} ({U}{U} if that Island is snow)? Spend this mana only to pay cumulative upkeep costs.",
			AppliesTo: func(prod game.ManaProduced, source *game.Card, _ *game.Game) bool {
				return prod.Source.HasSubtype(source.TextSubtype("Island"))
			},
			Produced: func(prod game.ManaProduced, _ *game.Card, _ *game.Game) string {
				if prod.Source.HasSupertype("Snow") {
					return "{U}{U}"
				}
				return "{U}"
			},
			Optional:     true,
			Restrictions: []string{game.ManaRestrictCumulativeUpkeep},
		}},
	})
}
