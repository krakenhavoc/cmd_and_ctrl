package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Scaled Destruction — Sorcery {4}{W}{W} (Mystery Booster 2 playtest, S82 gap7 batch f042, #6479):
//
//	"Choose one or more —
//	 • Destroy all small creatures.
//	 • Destroy all medium creatures.
//	 • Destroy all large creatures.
//	 (A small creature has total power and toughness 4 or less, medium is 5—8, and large is 9 or
//	 more.)"
//
// Austere Command's shape: each chosen sweep resolves in printed order (CR 608.2c) and re-reads the
// battlefield, with a creature's size its power plus toughness through the layers.
//
// No simplification.
func init() {
	sweep := game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDestroy, Partial: true}}
	effects.Register(effects.Spec{
		OracleID:     "570ab1ea-6fb4-49d9-a33d-f20cafbfc086",
		Name:         "Scaled Destruction",
		Completeness: effects.CompletenessFull,
		Modes: effects.ChooseOneOrMore(
			effects.ModeWithPurpose(effects.Mode("Destroy all small creatures."), sweep),
			effects.ModeWithPurpose(effects.Mode("Destroy all medium creatures."), sweep),
			effects.ModeWithPurpose(effects.Mode("Destroy all large creatures."), sweep),
		),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			sizes := []effects.CardPredicate{effects.OldF042SizeBetween(0, 4), effects.OldF042SizeBetween(5, 8), effects.OldF042SizeBetween(9, -1)}
			for i, match := range sizes {
				if !ctx.HasMode(i) {
					continue
				}
				if err := (effects.DestroyAllMatching{Match: match}).Apply(ctx); err != nil {
					return err
				}
			}
			return nil
		},
	})
}
