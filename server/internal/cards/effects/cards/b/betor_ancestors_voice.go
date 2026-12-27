package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Betor, Ancestor's Voice — Legendary Creature — Spirit Dragon
// {2}{W}{B}{G}, 3/5:
//
//	"Flying, lifelink
//	 At the beginning of your end step, put a number of +1/+1
//	 counters on up to one other target creature you control equal to
//	 the amount of life you gained this turn. Return up to one target
//	 creature card with mana value less than or equal to the amount of
//	 life you lost this turn from your graveyard to the battlefield."
//
// The commander of the #1117 life-swap deck. Both halves read off
// Game.TurnTally — LifeGained for the counters, LifeLost for the
// reanimation bound — which is the per-turn record the engine keeps
// as EventChangeLife fires (#586), not an event-log scan.
//
// # One trigger, two target clauses in two zones
//
// One printed ability with two "up to one" target clauses that point
// at different zones: a creature on the battlefield and a creature
// card in a graveyard. That is the #764 multi-clause shape — Clauses
// builds one statement whose second clause has its own zone and its
// own predicate (Devious Cover-Up mixes the stack and a graveyard the
// same way), and the trigger's target pick asks each clause in turn
// (CR 603.3d). So it is one stack item, answered once, and the two
// sentences resolve in printed order: the counters, then the return.
// Neither reads anything the other writes.
//
// "Other target creature you control" excludes Betor by name, the
// same way every other "another target creature you control" in the
// catalog does.
//
// Zero is a legal answer to both clauses. With no life gained the
// first clause still targets and places no counters; with no life
// lost the bound is 0, so only a zero-cost creature card is a legal
// target and the clause is usually answered by choosing nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "990b5e12-6e04-4832-9d64-87278f12cbda",
		Name:            "Betor, Ancestor's Voice",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "lifelink"},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.Targeting(
				effects.AtYourEndStep("Betor, Ancestor's Voice — +1/+1 counters equal to the life you gained, then return a creature card within the life you lost",
					// Each clause is re-checked on its own (CR 608.2b), so a
					// creature that left in response costs the counters and
					// nothing else.
					effects.Do(effects.CountersForLifeGainedOnClause{Slot: 0}, effects.ReanimateClause{Slot: 1})),
				effects.Clauses(
					effects.Beneficial(effects.Another(effects.TargetCreature("up to one other target creature you control",
						effects.YouControl())).WithCount(0, 1)),
					effects.TargetCardInGraveyard("up to one target creature card in your graveyard with mana value at most the life you lost this turn",
						effects.YouOwn(), effects.Creature(), effects.ManaValueAtMostLifeLostThisTurn()).WithCount(0, 1),
				),
			), effects.ForTargets(effects.Reanimates(1))), // #6699
		},
	})
}
