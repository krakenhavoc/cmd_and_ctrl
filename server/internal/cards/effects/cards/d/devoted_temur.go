package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Devoted Temur — Creature — Orc Ranger {2}{R}, 2/2 (Unknown Event, S82 gap7
// f055, #6479):
//
//	"Haste
//	 When this creature enters, target creature gets +X/+X until end of turn,
//	 where X is your devotion to Temur. (Each {G}, {U}, or {R} in the mana
//	 costs of permanents you control counts towards your devotion to Temur.)"
//
// X is counted as the ability resolves (CR 608.2h), Devoted Temur's own {R}
// included; a target that has become illegal gets nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "b8788f84-f892-4fc3-9e98-3520bc496509",
		Name:            "Devoted Temur",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Devoted Temur — target creature gets +X/+X until end of turn, where X is your devotion to Temur",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					id, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					x := effects.DevotionToTemur(g, item.Controller)
					return effects.BoostUntilEOT{Target: id, Power: x, Toughness: x, Label: "Devoted Temur — +X/+X until end of turn"}.Apply(ctx)
				}), effects.TargetCreature("target creature")),
		},
	})
}
