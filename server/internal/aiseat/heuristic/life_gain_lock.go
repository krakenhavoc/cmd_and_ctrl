package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// life_gain_lock.go is Config.LifeGainReadsLock (#7708): a life-gain
// payoff never fires while the bot can't gain life.
//
// The view says when a seat can't gain life (PlayerView.CantGainLife,
// CR 119.7: The Lord of Pain, Erebos, Skullcrack), but nothing in the
// policy read it. Every "whenever you gain life" row (Fires life_gain)
// counted the bot's expected life gain (expectedLifeGain, deathLifeGain,
// foodLifeGain) as if it could gain life. In judged51's
// judged-2beb727f-1545-s2 (seed 7830305, round 9) the bot sat at 13
// life under heuristic1's The Lord of Pain ("Your opponents can't gain
// life") and spent {2}{G} on Gourmand's Talent's level 2, a 3/3 Raccoon
// on each turn's first life gain, priced at +4.35 over a Clue's draw.
//
// With the switch on and the bot's seat unable to gain life, a
// life_gain row fires never (firingRowYield, levelFirings), and a Class
// level whose every addition fires on life gain is priced at
// lockedLevelValue, below the flat ActivateBase of the activations it
// competes with but over passing: the level stays bought for when the
// lock ends. A seat that can gain life is priced as before.

// lockedLevelShare is the share of ActivateBase a level-up keeps when
// everything it adds waits on a life gain the bot can't have.
const lockedLevelShare = 0.5

// lifeGainLocked reports whether the bot can't gain life right now
// (Config.LifeGainReadsLock).
func (st *state) lifeGainLocked(cfg Config) bool {
	return cfg.LifeGainReadsLock && st.seat != nil && st.seat.CantGainLife
}

// lockedLifeLevel reports whether row is a level-up whose every
// addition fires on the bot's life gain, while the bot can't gain life.
func (st *state) lockedLifeLevel(cfg Config, row *protocol.ActivatedAbilityView) bool {
	if !st.lifeGainLocked(cfg) || row == nil || len(row.LevelAdds) == 0 || len(row.LevelAnthems) > 0 {
		return false
	}
	for i := range row.LevelAdds {
		if row.LevelAdds[i].Fires != "life_gain" {
			return false
		}
	}
	return true
}
