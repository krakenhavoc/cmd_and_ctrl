package cardsap

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Arcbound Mamba — Artifact Creature — Snake {3}{G}, 0/0 (Unknown Event, S82 gap
// batch f051, #6479):
//
//	"Deathtouch
//	 Poison Modular 2 (This creature enters the battlefield with two +1/+1
//	 counters on it. When it dies, you may put its +1/+1 counters on target
//	 player or artifact creature. If they're put on a player this way, they
//	 become poison counters.)"
//
// Modular's own two halves, written out because the keyword's trigger targets
// only an artifact creature (game/modular.go). It enters with two +1/+1 counters
// (CR 614.1c). When it dies, its controller may put as many +1/+1 counters as it
// had, read from its last-known information (CR 603.10a, 608.2h), on a target
// artifact creature, or, aimed at a player, as that many poison counters instead
// (CR 122.1f, 104.3d). The target is chosen as the trigger is put on the stack
// and rechecked as it resolves (CR 608.2b); declining the "may" does nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "0cbb89eb-052b-4239-8e66-27ba251201d2",
		Name:            "Arcbound Mamba",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"deathtouch"},
		Replacements: []game.ReplacementEffect{
			effects.B10EntersWithCounters(game.CounterPlusOne, 2, "Arcbound Mamba: enters with two +1/+1 counters (poison modular 2)"),
		},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.Optional(effects.WhenThisDies("Arcbound Mamba — you may put its +1/+1 counters on target player or artifact creature; on a player they become poison counters",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						info, ok := ctx.SourcePermanent()
						if !ok {
							return nil
						}
						n := info.Counters[game.CounterPlusOne]
						t, ok := ctx.ClauseTarget(0)
						if !ok || n <= 0 {
							return nil
						}
						if t.Kind == game.TargetPlayer {
							return g.AddPlayerCounterByForEffect(item.Controller, t.ID, game.CounterPoison, n)
						}
						if c, found := g.LookupCardForEffect(t.ID); !found || !effects.OnBattlefield(g, t.ID) || !c.IsCreature() || !c.IsArtifact() {
							return nil
						}
						return effects.AddCounter{Target: t.ID, Kind: game.CounterPlusOne, N: n}.Apply(ctx)
					}), "Arcbound Mamba — put its +1/+1 counters on target player or artifact creature?"),
				arcboundMambaTarget()),
		},
	})
}

// arcboundMambaTarget is "target player or artifact creature".
func arcboundMambaTarget() *game.TargetSpec {
	return &game.TargetSpec{
		Mode:    "player_or_artifact_creature",
		Label:   "target player or artifact creature",
		Players: true,
		Zones:   []game.ZoneKind{game.ZoneBattlefield},
		CardOK: func(_ *game.Game, _ uuid.UUID, c game.Card, _ game.ZoneKind) bool {
			return c.IsCreature() && c.IsArtifact()
		},
		Min: 1, Max: 1,
	}
}
