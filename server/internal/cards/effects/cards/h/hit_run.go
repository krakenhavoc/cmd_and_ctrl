package cardsh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hit // Run — Split Instant {1}{B}{R} // {3}{R}{G} (Dissension, S82 OLD gap
// d071, #5598), the two halves registered as ADR 0034 faces:
//
//	Hit: "Target player sacrifices an artifact or creature of their choice. Hit
//	      deals damage to that player equal to that permanent's mana value."
//	Run: "Attacking creatures you control get +1/+0 until end of turn for each
//	      other attacking creature."
//
// Hit is Abzan Advantage's keyed sacrifice with the damage as the run's
// continuation: the target player chooses (CR 701.21a), and the damage uses the
// sacrificed permanent's mana value as it last existed (0 for a token with no
// cost, and nothing for no sacrifice). Run counts the attacking creatures as it
// resolves and gives each of yours its own +1/+0 for every other attacker
// (CR 608.2h: the amount is fixed on resolution), including another player's.
// With nothing attacking it does nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2554a591-8592-4a9f-a4dc-eb9a7e6dc3eb",
		Name:         "Hit",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(game.TargetPurpose{Slot: 0, Sacrifices: "artifact or creature"})},
		Targets:      effects.TargetPlayer("target player"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			victim, ok := effects.FirstLegalPlayerTarget(ctx)
			if !ok {
				return nil
			}
			return ctx.Game.PlayerSacrificesThenKeyedForEffect(ctx.Source(), victim,
				effects.SacrificeSpec("an artifact or creature", effects.Or(effects.Artifact(), effects.Creature())),
				"Hit — sacrifice an artifact or creature", 1, hitSacrificed, []uuid.UUID{victim, ctx.Controller()})
		},
	})
	effects.Register(effects.Spec{
		OracleID:     "2554a591-8592-4a9f-a4dc-eb9a7e6dc3eb#1",
		Name:         "Run",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerCombatGrant},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			attackers := effects.AttackingCreatures(ctx.Game)
			n := len(attackers) - 1
			if n <= 0 {
				return nil
			}
			for _, id := range attackers {
				c, ok := ctx.Game.LookupCardForEffect(id)
				if !ok || c.Controller != ctx.Controller() {
					continue
				}
				if err := (effects.BoostUntilEOT{Target: id, Power: n, Label: "Run — +1/+0 for each other attacking creature"}).Apply(ctx.AsGroupMember()); err != nil {
					return err
				}
			}
			return nil
		},
	})
}

var hitSacrificed = game.RegisterPromptRunThen("prompt-run/s82-old-d071-hit-damage", func(g *game.Game, r game.RunDone) error {
	if len(r.Carry) < 2 {
		return nil
	}
	cards := r.Sacrifices().Cards()
	if len(cards) == 0 {
		return nil
	}
	c, ok := g.LookupCardForEffect(cards[0])
	if !ok || c.ManaValue() <= 0 {
		return nil
	}
	return effects.DealDamage{Source: r.Source, Target: r.Carry[0], Amount: c.ManaValue()}.Apply(effects.KeyedContext(g, r.Carry[1], r.Source))
})
