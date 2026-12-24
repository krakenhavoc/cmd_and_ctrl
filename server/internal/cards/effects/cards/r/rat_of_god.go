package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rat of God — Kindred Sorcery — Rat {3}{B}{B} (Unknown Event, S82 gap7 f067,
// #6479):
//
//	"Destroy all non-Rat creatures. They can't be regenerated, of course. Then
//	 each player amasses Rats X, where X is the number of Rats they control."
//
// A wrath that skips Rats and ignores regeneration (CR 701.19c). Once the
// destruction has settled (its tail runs after any replacement prompt it paused
// on), each player in turn order from the active player amasses Rats X, X read
// as that player amasses: the Rats they control then, the survivors and any Army
// an earlier amass turned into a Rat included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "05bebb63-0e3a-42c2-a5c1-6a3f7d60dd5e",
		Name:         "Rat of God",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDestroy, SparesSubtype: "Rat"}},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.DestroyAllMatching{
				Match:             effects.And(effects.Creature(), effects.Not(effects.Subtype("Rat"))),
				CantBeRegenerated: true,
				ThenTail:          ctx.ItemTail(ratOfGodAmass),
			}.Apply(ctx)
		},
	})
}

// ratOfGodAmass is "then each player amasses Rats X". An on-disk key.
var ratOfGodAmass = effects.CardTail("tail/rat-of-god-amass", func(ctx *effects.Context, _ game.TailOutcome) error {
	for _, p := range effects.ApnapPlayers(ctx.Game) {
		x := 0
		for _, c := range ctx.Game.BattlefieldCardsForEffect() {
			if c.Controller == p && c.HasSubtypeWord("Rat") {
				x++
			}
		}
		if err := (effects.Amass{Controller: p, Subtype: "Rat", N: x}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
})
