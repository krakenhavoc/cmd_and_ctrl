package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// Bite Down — Instant {1}{G} (EDHREC rank 2758):
//
//	"Target creature you control deals damage equal to its power to
//	 target creature or planeswalker you don't control."
//
// The green one-sided fight. Two target CLAUSES (#764), read
// positionally — the Soul's Fire shape: slot 0 is the damage SOURCE,
// whose power is read as the spell resolves (a pump in response
// scales it) and whose deathtouch and lifelink the damage carries,
// as printed; slot 1 is the recipient. A creature that left in
// response deals nothing; a recipient that left takes nothing.
//
// Each slot carries its OWN predicate, so "you control" and "you
// don't control" are enforced at announce (CR 601.2c) and re-checked
// per slot at resolution (CR 608.2b). Before #764 a target spec was
// one predicate over every slot, so the clause had to widen to "a
// creature or planeswalker" over both halves and check the rest at
// resolution, where a mismatched pair simply did nothing; that
// caveat is gone.
//
// No simplification.
func init() {
	Register(BitingSpell("623903de-3c04-4745-9af3-d7ec9fb2574d", "Bite Down"))
}

// bitingSpell is the whole spec of a vanilla "target creature you control
// deals damage equal to its power to target creature or planeswalker you
// don't control" instant (Bite Down, Master's Rebuke).
func BitingSpell(oracleID, name string) Spec {
	return Spec{
		OracleID:     oracleID,
		Name:         name,
		Completeness: CompletenessFull,
		// #4734: one-sided fight, damages a creature or planeswalker.
		// #6700: slot 0 is the damage's source, so a bot prices slot 1
		// by the biter's power and the recipient's protection.
		Purpose: BitePurpose(),
		Targets: Clauses(
			TargetCreature("target creature you control", YouControl()),
			TargetPermanent("target creature or planeswalker you don't control",
				Or(Creature(), Planeswalker()), OpponentControls()),
		),
		OnResolve: OneSidedBite,
	}
}

// BitePurpose is a one-sided bite's declared purpose: it removes, and
// slot 0 deals damage equal to its power to the pick in the other slot
// (#6700, #7099). It goes on a spell whose bite is the biter's power as it
// stands; one that grows the biter first is CounterThenBitePurpose.
func BitePurpose() game.Purpose {
	return game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(game.TargetPurpose{Slot: 0, Bites: true})}
}

// CounterThenBitePurpose is BitePurpose for a bite whose biter gets n
// +1/+1 counters first (#8308): Felling Blow's "put a +1/+1 counter on
// target creature you control. Then that creature deals damage equal to
// its power to target creature you don't control" is 1.
func CounterThenBitePurpose(n int) game.Purpose {
	return game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(game.TargetPurpose{Slot: 0, Bites: true, BiterCounters: n})}
}

// oneSidedBite is "target creature you control deals damage equal to
// its power to target creature or planeswalker you don't control" as
// a spell's whole resolution, read off a two-clause announcement:
// slot 0 deals, slot 1 takes. Bite Down and Stump Stomp share it.
func OneSidedBite(_ *game.StackItem, ctx *Context) error {
	return OneSidedBiteTimes(ctx, 1)
}

// oneSidedBiteTimes is oneSidedBite dealing `times` times the biter's
// power — Chocobo Kick's kicked "twice that much damage instead" (#5358).
// Nothing is dealt unless both picks are still legal (CR 608.2b).
func OneSidedBiteTimes(ctx *Context, times int) error {
	biter, ok := ctx.ClauseTarget(0)
	if !ok || biter.Kind != game.TargetCard {
		return nil
	}
	victim, ok := ctx.ClauseTarget(1)
	if !ok || victim.Kind != game.TargetCard {
		return nil
	}
	c, ok := ctx.Game.LookupCardForEffect(biter.ID)
	if !ok {
		return nil
	}
	return DealDamage{Source: biter.ID, Target: victim.ID, Amount: times * c.CurrentPower()}.Apply(ctx)
}
