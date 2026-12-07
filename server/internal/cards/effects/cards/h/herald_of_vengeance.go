package cardsh

import (
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Herald of Vengeance — Creature — Angel {3}{W}{W} 4/5 (Alchemy: New Capenna,
// S82 GAP8 g050, seam S8-30, #6479):
//
//	"Flying
//	 When Herald of Vengeance enters the battlefield, destroy each permanent
//	 you don't control that has the same name as a permanent that dealt
//	 damage to you last turn."
//
// "A permanent that dealt damage to you last turn" is the previous turn's
// record of the permanents that dealt damage to each player, by the name
// each had as it dealt it (game/damaged_by_name_last_turn.go), so the
// permanent may since have died or changed. The names are read as the
// trigger resolves and every permanent you don't control with one of them
// is destroyed at once (a face-down permanent has no name, CR 708.2, and is
// never matched). Names compare as card names do, ignoring case.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c1b840a4-4774-45ab-9aab-13bdfb461e07",
		Name:            "Herald of Vengeance",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Herald of Vengeance — destroy each permanent you don't control with the name of a permanent that dealt damage to you last turn",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					names := ctx.Game.PermanentNamesThatDamagedLastTurnForEffect(ctx.Controller())
					if len(names) == 0 {
						return nil
					}
					return effects.DestroyAllMatching{Match: func(_ *game.Game, you uuid.UUID, c game.Card) bool {
						name := c.Effective().Name
						return c.Controller != you && name != "" && slices.ContainsFunc(names, func(n string) bool { return strings.EqualFold(n, name) })
					}}.Apply(ctx)
				}))),
		},
	})
}
