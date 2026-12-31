package heuristic

// star_drain_ally.go is #10399: at a Star table a death drain's target
// player is an enemy whenever one is in the game, unless the drain takes
// an ally of convenience out.
//
// drainTargetValue prices a drain trigger's player pick as the opponent
// closest to dead. At a Star table that counted the bot's allies of
// convenience, its two neighbours, whose departure wins the bot nothing
// (ADR 0252 §6): 29 of 86 drain picks in 15 Star games went at one. In
// seed 61963301 a Falkenrath Noble batch of 13 drained an ally on 18 out
// of the game, one point at a time, while the bot's enemies sat at 48
// and 37. That ally's enemies were the bot's enemy and the bot's other
// ally, so the enemy then needed only the bot gone, and won.
//
// data196 priced every drain at such an ally below every enemy, and in
// same-seed replays the drainer did worse in all four games whose winner
// changed. A drain that finishes a seat still removes a player who can
// attack the bot. So this is the milder rule: a drain at an ally of
// convenience that leaves it alive (a point of chip at a seat whose
// departure wins the bot nothing) is priced below every enemy still in
// the game, and above a wasted pick (−50). A drain that takes the ally
// out keeps its closest-to-dead price, unless the ally's departure wins
// the game for somebody else (star_kingmaker.go's starHandsWin). A
// racing ally, one departure from ending the bot's game, keeps its
// price, and so does every other table. It follows #9888's
// Config.StarAllyRemoval (star_removal.go), as removal does.

// starAllyDrainValue is the price of drain pick at seat whose life after
// the bot's pending drains is life and whose drain takes amount: ok is
// false when the pick keeps drainTargetValue's own price.
func (st *state) starAllyDrainValue(cfg Config, seat string, life, amount int) (float64, bool) {
	if !cfg.StarAware || !cfg.StarAllyRemoval || seat == st.me || !starAllyOfConvenience(st.evals[seat]) {
		return 0, false
	}
	if life <= amount && (st.view == nil || !starHandsWin(st.view, st.me, seat)) {
		return 0, false
	}
	// Below the lowest-priced enemy still in the game.
	v := 100 - float64(life)
	enemy := false
	for id, e := range st.evals {
		if id == st.me || e == nil || e.Eliminated || e.Life <= 0 || e.StarWeight != StarEnemyWeight {
			continue
		}
		left := e.Life - st.pendingDrainsAt(cfg, id)
		if left <= 0 || e.CantLoseLife {
			continue
		}
		enemy = true
		v = min(v, 100-float64(left)-1)
	}
	if !enemy {
		return 0, false
	}
	return max(v, -49), true
}
