package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

const autoKeyLifeGrant = "auto-key/tap-gain-3"

// Auto-Key — Artifact — Contraption (Unstable, S82 GAP7 f144, #6479):
//
//	"Whenever you crank this Contraption, until end of turn, target creature
//	 becomes an artifact in addition to its other types and gains "{T}: You
//	 gain 3 life.""
//
// One effect, one timestamp: the layer 4 type-add and the layer 6 grant of
// an ordinary {T} ability (ADR 0093), until end of turn. The granted
// ability is the creature's own, so summoning sickness applies to it (CR
// 302.6).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7f7e3701-6d65-4dde-8fcd-ce43ccef19e5",
		Name:         "Auto-Key",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: autoKeyLifeGrant,
			Activated: []effects.ActivatedAbility{{
				Label:   "{T}: You gain 3 life.",
				Cost:    game.AbilityCost{Tap: true},
				Purpose: game.Purpose{LifeGain: 3, Answers: game.AnswerValue},
				Effect:  effects.Do(effects.GainLife{Amount: 3}),
			}},
			Text: "{T}: You gain 3 life.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCrankThis("Auto-Key", autoKeyResolve), effects.TargetCreature("target creature")),
		},
	})
}

func autoKeyResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	t, ok := ctx.ClauseTarget(0)
	if !ok {
		return nil
	}
	return effects.GrantAbilitiesFor{
		Target: t.ID,
		Keys:   []string{autoKeyLifeGrant},
		Also:   []game.Mod{game.AddTypesMod("Artifact")},
		Label:  "Auto-Key — artifact and {T}: You gain 3 life",
	}.Apply(ctx)
}
