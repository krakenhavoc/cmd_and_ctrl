package heuristic

// confirm_life_attack.go is #9036's Config.ConfirmLifeReadsAttack: the life
// a confirm's accept costs is charged at the life the opposing board
// leaves.
//
// choiceConfirm priced a life cost with costValue: the LifePayoff proxy
// less LifeCostValue at the bot's life now. Nothing read the attack that
// comes before the bot's next turn. #7117 (declared_life.go) fixed that
// for an activated row and #8239 (fetch_own_land.go) for a fetch, but
// the prompt never was. In look10's seed 1010000 (round 8) the
// mono-green seat at 12 life paid 4 for a Forest off Sylvan Library: 4
// points at 12 cost 1.28 against a proxy of 1.40, so "Pay 4 life" scored
// 1.12 over the decline's 0.5. heuristic1 then swung eight creatures at
// it, two were chumped, and it died at exactly 0. Kept at 12 it lives on
// 4.
//
// With the switch on, the life is charged as declaredRowLife charges it:
// at the total the strongest opponent's attack leaves (attackReach, half
// of the non-evasive power blocked when the bot has creatures), never
// below the life paid. The price is quadratic under DangerLife, so 4 at
// 12 facing a reach of 8 is dear, and 4 at 12 facing nothing, or at 30
// facing the same board, is what it was. With the bot's own turn next
// (an extra turn, extra_turn_crack.go) no attack comes first, and the
// price is unchanged.

// confirmLifeAttack is what to add to costValue's price of a confirm that
// pays life: 0 or less, 0 with the switch off.
func (p *Policy) confirmLifeAttack(st *state, life int) float64 {
	if st.myEval == nil {
		return 0
	}
	return p.confirmLifeAttackAt(st, st.myEval.Life, life)
}

// confirmLifeAttackAt is confirmLifeAttack for a bot that will be at `now`
// life when it answers: a cast that asks whether the bot would pay the ward
// it meets (castWardDeclined, #9611).
func (p *Policy) confirmLifeAttackAt(st *state, now, life int) float64 {
	if !p.cfg.ConfirmLifeReadsAttack || life <= 0 || st.myEval == nil || p.ownTurnNext(st) {
		return 0
	}
	left := max(now-p.attackReach(st), life)
	if left >= now {
		return 0
	}
	return st.w.LifeCostValue(now, life) - st.w.LifeCostValue(left, life)
}
