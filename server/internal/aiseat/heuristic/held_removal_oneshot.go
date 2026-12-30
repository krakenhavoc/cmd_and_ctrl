package heuristic

// held_removal_oneshot.go is #10296: held removal that only one-shot
// mana makes castable still keeps its mana in the bot's own main phase.
//
// With Config.HoldRemovalMana, holdCards (holdup.go) makes held instant
// removal a hold card at its cast's cost, and holdUp skips a hold card
// the plan's mana model cannot pay (canPay on manaAvailable). That model
// leaves one-shot mana out (ADR 0136, plan_oneshot_refunds.go), but the
// engine offers a cast a Treasure pays for, and an X wipe at the largest
// X the Treasure included pays. So whenever a Treasure made the
// difference, the removal made no hold, and the turn's line spent its
// mana:
//
//   - judged153's seed 15350803 (round 10, seq 1700): blc-family-matters,
//     at 6 life with eight lands and a Treasure, held Starstorm for X=7
//     (+75.73, "it stops the attack that kills me next") and cast
//     Commander's Sphere → Prismari Command → Thopter Engineer (+14.65).
//     Its lands make one red, so the Treasure pays one {R}. Starstorm was
//     left at X=2, and the seat died to that attack the next round.
//   - seed 15350700 (round 8, seq 1634): otc-most-wanted, at 6 life with
//     Plains, Swamp and a Treasure, held Terminate (+23.40 at a 12/12
//     Angelic Aberration) and cast Dream-Thief's Bandana (+0.60) with the
//     mana. Terminate was never castable again.
//
// So a held removal cast that only one-shot mana makes payable keeps the
// mana the model counts: its cost less what the one-shot units pay, each
// one a coloured symbol it makes or one generic, when base pays the rest.
// The one-shot source still pays its part when the removal is cast, so
// the cast it was priced at is the cast the hold keeps.

// heldRemovalHoldCost is the cost a held removal's hold card keeps open.
// holdCards asks it under Config.HoldRemovalMana, the switch it extends.
func (p *Policy) heldRemovalHoldCost(st *state, cost manaCost) manaCost {
	if cost.total() == 0 {
		return cost
	}
	base := st.manaAvailable(p.manaModel(st))
	if canPay(base, cost) {
		return cost
	}
	if kept, ok := keptBeside(base, cost, p.oneShotUnits(st)); ok {
		return kept
	}
	return cost
}

// keptBeside is cost less what the units oneShot pay, each a coloured
// symbol of cost it makes or one generic, such that base pays the rest.
// False when no such split exists.
func keptBeside(base []manaUnit, cost manaCost, oneShot []manaUnit) (manaCost, bool) {
	if canPay(base, cost) {
		return cost, true
	}
	if len(oneShot) == 0 {
		return manaCost{}, false
	}
	u, rest := oneShot[0], oneShot[1:]
	for k, sym := range cost.colored {
		if u&sym&manaAny == 0 || (k > 0 && cost.colored[k-1] == sym) {
			continue
		}
		less := cost
		less.colored = append(append([]manaUnit(nil), cost.colored[:k]...), cost.colored[k+1:]...)
		if kept, ok := keptBeside(base, less, rest); ok {
			return kept, true
		}
	}
	if cost.generic > 0 {
		less := cost
		less.generic--
		return keptBeside(base, less, rest)
	}
	return keptBeside(base, cost, rest)
}
