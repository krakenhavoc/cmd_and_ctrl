package cardsg

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gauntlets of Chaos — Artifact {5} (Legends, S82 OLD batch 876, #5639):
//
//	"{5}, Sacrifice this artifact: Exchange control of target artifact, creature, or land
//	 you control and target permanent an opponent controls that shares one of those types
//	 with it. If those permanents are exchanged this way, destroy all Auras attached to them."
//
// Legerdemain's exchange over two clauses, with a relation of its own (#6196 family:
// SharesAnArtifactCreatureOrLandTypeWithTarget): the second pick is a permanent an opponent controls that is an
// artifact when the first is, a creature when it is, or a land when it is. Both are announced with the
// activation and judged again as it resolves; the sacrifice is a cost, so the Gauntlets are gone by then. The
// exchange is all or nothing (CR 701.12a) and has no duration (CR 611.2a); the Auras are destroyed only if it
// happened, and are every Aura attached to either permanent once it is done, whoever controls them.
func init() {
	kinds := effects.Or(effects.Artifact(), effects.Creature(), effects.Land())
	effects.Register(effects.Spec{
		OracleID:     "924ef69f-9977-439c-ace9-353b429e4be6",
		Name:         "Gauntlets of Chaos",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{5}, Sacrifice this artifact: Exchange control of target artifact, creature, or land you control and target permanent an opponent controls that shares one of those types with it. If those permanents are exchanged this way, destroy all Auras attached to them.",
			Purpose: game.Purpose{Answers: game.AnswerRemove},
			Cost:    effects.Plus(effects.ManaCost("{5}"), effects.SacrificeThis()),
			Targets: effects.Clauses(
				effects.TargetPermanent("target artifact, creature, or land you control", effects.And(kinds, effects.YouControl())),
				effects.SharesAnArtifactCreatureOrLandTypeWithTarget(
					effects.TargetPermanent("target permanent an opponent controls that shares one of those types with it", effects.And(kinds, effects.OpponentControls())), 0),
			),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				a, okA := ctx.ClauseTarget(0)
				b, okB := ctx.ClauseTarget(1)
				if !okA || !okB || len(ctx.LegalTargets()) != 2 {
					return nil
				}
				done, err := effects.ExchangeControl{A: a.ID, B: b.ID, Label: "Gauntlets of Chaos — exchange control"}.ApplyAndReport(ctx)
				if err != nil || !done {
					return err
				}
				return effects.DestroyAllMatching{Match: func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
					return c.HasSubtype("Aura") && (c.AttachedTo.ID == a.ID || c.AttachedTo.ID == b.ID)
				}}.Apply(ctx)
			},
		}},
	})
}
