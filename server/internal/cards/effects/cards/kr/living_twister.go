package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Living Twister — Creature — Elemental {R}{R}{G} 2/5 (Commander 2018, S82 older-set gap c008, #5526):
//
//	"{1}{R}, Discard a land card: This creature deals 2 damage to any target.
//	 {G}: Return a tapped land you control to its owner's hand."
//
// The first ability is Molten Vortex's land-card discard with this creature as the
// source of the damage. The second returns a tapped land of yours chosen on
// resolution, not a target (Azorius Chancery's bounce): a land that is untapped as it
// resolves is not a candidate, and with none nothing happens (CR 609.3).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "206f7eaf-1e0b-48ea-9c40-38902e109e4f",
		Name:         "Living Twister",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{1}{R}, Discard a land card: This creature deals 2 damage to any target.",
				Cost:    effects.Plus(effects.ManaCost("{1}{R}"), effects.DiscardCardsMatching(1, "a land card", game.Card.IsLand)),
				Targets: effects.TargetAny(),
				Purpose: effects.ForTargets(effects.DamageToTarget(0, 2)),
				Effect:  effects.SourceDealsDamageToEachLegalTarget(2),
			},
			{
				Label:   "{G}: Return a tapped land you control to its owner's hand.",
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Cost:    effects.ManaCost("{G}"),
				Effect: effects.Do(effects.ReturnOneYouControl{
					Match:    func(c game.Card) bool { return c.IsLand() && c.Tapped },
					Question: "Living Twister — return a tapped land you control to its owner's hand",
				}),
			},
		},
	})
}
