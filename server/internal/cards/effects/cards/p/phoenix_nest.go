package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Phoenix Nest — Plane — Atlanta (Unknown Event playtest, GAP7 seam S7-02,
// #6479):
//
//	"When you planeswalk here, this plane deals 4 damage to each creature
//	 without flying.
//	 Creatures you control with flying have lifelink.
//	 Whenever chaos ensues, return up to three target creature cards in your
//	 graveyard to the battlefield with a flying counter on each of them.
//	 Creatures you control gain haste until end of turn."
//
// A plane (ADR 0216 slice 4). The plane is the damage's source. "With a
// flying counter on each of them" is an entry with counters (the counters
// are the entry's own, CR 122.6), and the returned cards enter together.
// The haste is read as the ability resolves, so a returned creature gets it.
// "You" is the planar controller.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "208c0d17-de21-4441-bdf0-0c4554db02c7",
		Name:         "Phoenix Nest",
		Completeness: effects.CompletenessFull,
		// ADR 0126 §6: a creature with flying is spared.
		Purpose: game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 4, Partial: true, SparesKeyword: "flying"}},
		Static: []game.StaticAbility{effects.WithKeywordHave(effects.CreaturesYouControl, "flying",
			"Creatures you control with flying have lifelink.", "lifelink")},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithSweep(effects.WhenYouPlaneswalkToThis("Phoenix Nest — 4 damage to each creature without flying",
				func(g *game.Game, item *game.StackItem) error {
					return effects.DamageEachMatching(effects.NewContext(g, item), effects.And(effects.Creature(), effects.WithoutKeyword("flying")), 4)
				}), game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 4, Partial: true, SparesKeyword: "flying"}),
			effects.Targeting(effects.WheneverChaosEnsues("Phoenix Nest — return up to three creature cards with a flying counter; creatures you control gain haste",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if err := effects.PutCardsFromZoneTogetherWith(ctx, game.ZoneGraveyard, effects.LegalTargetCardIDs(ctx),
						game.ZoneEntryOptions{EntersWithCounters: map[string]int{game.CounterFlying: 1}}, game.TailRef{}, 0); err != nil {
						return err
					}
					return effects.GrantKeywordUntilEOT{Match: effects.And(effects.Creature(), effects.YouControl()), Keywords: []string{"haste"}, Label: "Phoenix Nest — haste"}.Apply(ctx)
				}),
				effects.UpToNCardsInYourGraveyard("up to three target creature cards in your graveyard", 3, effects.Creature(), effects.YouOwn())),
		},
	})
}
