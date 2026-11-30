package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Part Water — Sorcery {X}{X}{U} (Legends, S82 OLD batch 877, #5639):
//
//	"X target creatures gain islandwalk until end of turn. (They can't be
//	 blocked as long as defending player controls an Island.)"
//
// Exactly X targets (CountFromX), each still legal at resolution gains
// islandwalk until end of turn (CR 608.2b); X of zero targets nothing.
func init() {
	targets := effects.TargetCreature("X target creatures")
	targets.CountFromX = true
	effects.Register(effects.Spec{
		OracleID:     "8d51d448-14a6-4125-aa80-159ed6afbd03",
		Name:         "Part Water",
		Completeness: effects.CompletenessFull,
		Targets:      targets,
		Purpose:      effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0, "islandwalk")),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			for _, t := range ctx.LegalTargets() {
				if t.Kind != game.TargetCard {
					continue
				}
				if err := (effects.GrantKeywordUntilEOT{Target: t.ID, Keywords: []string{"islandwalk"}, Label: "Part Water — islandwalk until end of turn"}).Apply(ctx); err != nil {
					return err
				}
			}
			return nil
		},
	})
}
