package heuristic

// fog_hold_blockers.go is #8274's Config.FogHoldSkipsAttackers: a held
// fog reads the attack coming at the bot with only the creatures that
// will be home to block it.
//
// attackReach (declared_life.go) halves an opponent's non-evasive power
// whenever the bot has a creature. A main-phase hold (holdCards) asks it
// before the bot's own combat, and in that combat the bot may attack with
// those creatures, which leaves them tapped through every opponent's
// turn. In data94's seed 9494300 (round 10, seq 1517) the bot at 12 life
// read heuristic1's 19 power as 11, so it tapped out for Commander's
// Sphere and Ms. Bumbleflower over a held Riot Control, attacked with all
// three of its creatures, and died to the 19 with the fog in hand.
//
// The owner's decision of 2026-12-25: in a main-phase fog hold, a creature
// the bot can attack with this turn (no vigilance, not summoning sick) is
// not counted as a blocker that stays home. So before the bot's attackers
// are declared on its own turn, a blocker is a creature that couldn't
// attack (couldAttack: tapped, summoning sick, no power, defender) or has
// vigilance. Any other time every creature counts, as before. The reading
// feeds shieldHoldValue, halfLifeFogHold and attackBounceHoldValue, the
// holds against an attack; attackReach's other readers (a life payment's
// price, a fetch) keep theirs.

// heldAttackReach is attackReach for a hold against an attack.
func (p *Policy) heldAttackReach(st *state) int {
	if !p.cfg.FogHoldSkipsAttackers {
		return p.attackReach(st)
	}
	return p.attackReachWith(st, st.homeBlockers() > 0)
}

// heldLethalReach is lethalAttackReach for a hold against an attack.
func (p *Policy) heldLethalReach(st *state) bool {
	if !p.cfg.FogHoldSkipsAttackers {
		return p.lethalAttackReach(st)
	}
	if p.cfg.HoldCommanderShields && st.cmdrHitReach() {
		return true
	}
	if st.myEval == nil || st.myEval.CantLoseLife {
		return false
	}
	return p.heldAttackReach(st) >= st.myEval.Life
}

// homeBlockers counts the bot's creatures a hold expects to be home to
// block before its next turn.
func (st *state) homeBlockers() int {
	if st.view == nil {
		return 0
	}
	attacksLeft := st.myTurn && (st.step == "precombat_main" || st.step == "begin_combat")
	n := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || !isCreature(c) {
			continue
		}
		if attacksLeft && couldAttack(c) && !hasKeyword(c, "vigilance") {
			continue
		}
		n++
	}
	return n
}
