package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Decree of Annihilation — Sorcery {8}{R}{R} (Scourge, S82 older-set gap d026,
// #5608):
//
//	"Exile all artifacts, creatures, and lands from the battlefield, all cards
//	 from all graveyards, and all cards from all hands.
//	 Cycling {5}{R}{R}
//	 When you cycle this card, destroy all lands."
//
// Worldfire's exile of every hand and graveyard after a mass exile from the
// battlefield (here of artifacts, creatures and lands), and Dismantling Wave's
// cycling trigger that works from the graveyard (CR 702.29d) and destroys every
// land.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6679b462-3c90-418c-8727-acd1a61d988b",
		Name:         "Decree of Annihilation",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepAllPermanents, How: game.SweepExile}},
		OnResolve: effects.ResolveSteps(
			effects.Instruction(func(ctx *effects.Context) error {
				return effects.ExileAllMatching{Match: effects.Or(effects.Artifact(), effects.Creature(), effects.Land())}.Apply(ctx)
			}),
			effects.Instruction(effects.S82OldB430ExileAllFromHandsAndGraveyards),
		),
		Activated: []effects.ActivatedAbility{effects.Cycling("{5}{R}{R}")},
		Triggered: []game.TriggeredAbility{
			effects.InGraveyard(effects.On(game.EventCycle, effects.Self,
				"Decree of Annihilation — cycled: destroy all lands",
				func(g *game.Game, item *game.StackItem) error {
					return effects.DestroyAllMatching{Match: effects.Land()}.Apply(effects.NewContext(g, item))
				})),
		},
	})
}
