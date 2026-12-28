package cardsbu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Case of the Market Melee — Enchantment — Case {1}{R} (Alchemy: Murders at
// Karlov Manor, S82 GAP7 f097, #6479):
//
//	"When this Case enters, it deals 1 damage to any target.
//	 Damage isn't removed from creatures during cleanup steps.
//	 To solve — Three or more creatures are damaged.
//	 Solved — Whenever you attack with one or more creatures, this Case deals
//	 that much damage divided as you choose among any number of targets."
//
// The enters trigger is a plain 1 damage. The static is
// Spec.CreaturesKeepDamageThroughCleanup, the all-creatures form of
// Ancient Adamantoise's CR 514.2 exemption (this permanent's own abilities
// must still be on, as for any static). The solve condition is the Case
// skeleton (ToSolve, ADR 0071): at your end step, read again on resolution
// (CR 603.4), three or more creatures on the battlefield have damage marked
// on them, whoever controls them. The solved trigger is one per attack
// declaration; "that much" is how many creatures you attacked with, fixed
// when the division is announced (CR 601.2d), any number of targets, each
// taking at least 1 (zero targets deals nothing).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:                          "d9233055-44d3-49ee-8926-ced8e042f043",
		Name:                              "Case of the Market Melee",
		Completeness:                      effects.CompletenessFull,
		CreaturesKeepDamageThroughCleanup: true,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Case of the Market Melee — it deals 1 damage to any target", caseOfTheMarketMeleePing),
				effects.TargetAny()),
			effects.ToSolve("Case of the Market Melee — to solve: three or more creatures are damaged",
				func(g *game.Game, controller, _ uuid.UUID) bool {
					n := 0
					for _, c := range g.BattlefieldCardsForEffect() {
						if !g.SeesForEffect(controller, &c) {
							continue
						}
						if c.IsCreature() && c.DamageMarked > 0 {
							n++
						}
					}
					return n >= 3
				}),
			effects.WhenSolved(effects.Targeting(effects.OncePerBatch(effects.On(game.EventAttack,
				func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
					return source != nil && effects.AttackDeclaredByYou(ev, source.Controller)
				},
				"Case of the Market Melee — solved: it deals that much damage divided as you choose among any number of targets",
				func(g *game.Game, item *game.StackItem) error {
					return effects.DealDividedDamage(effects.NewContext(g, item))
				})),
				effects.TargetAny().WithCount(0, 0).Dividing(effects.DivideBy(caseOfTheMarketMeleeAttackers)))),
		},
	})
}

// caseOfTheMarketMeleePing is the enters trigger: 1 damage to the target.
var caseOfTheMarketMeleePing = func(g *game.Game, item *game.StackItem) error {
	return effects.DamageToFirstTargetStep(1)(item, effects.NewContext(g, item))
}

// caseOfTheMarketMeleeAttackers is "that much": the creatures its
// controller declared as attackers this combat, read as the trigger is put on
// the stack.
var caseOfTheMarketMeleeAttackers = game.RegisterDivideAmount("case-of-the-market-melee-attackers",
	func(g *game.Game, a game.DivideAmountArgs) game.DivideSpec {
		n := 0
		for _, ref := range g.AttackersThisCombatForEffect() {
			if c, ok := g.LookupCardForEffect(ref.ID); ok && c.Controller == a.Controller {
				n++
			}
		}
		return game.DivideSpec{Total: n}
	})
