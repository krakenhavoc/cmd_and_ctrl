package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"

// chip_bar_held_gap.go is Config.ChipBarHeldGap (#9955): the hit a chip
// attack may cost is weighed against what the card gives up.
//
// hold_chip_attack.go (#7608) holds removal through an attack whose hit
// costs no more than PassThreshold (0.25), whatever the card is held for.
// judged127, seed 12710200, turn 7: at 48 life, with blockers home, the bot
// cast Swords to Plowshares at an attacking 3/3 Master of the Pearl
// Trident (+3.74), its hit priced 0.36, while Aetherborn Marauder (+6.91)
// and Drana (+6.85) stayed held. bestPickOf did not move the cast: 6.91 is
// under InCombatPickRatio × (3.74 + 0.36).
//
// Cast now, the card gets the attacker and its hit. Held, the bot takes the
// hit and keeps the card for its best held pick, which it may never get:
// holdRemovalShare of that pick's gap over the attacker, as holdUp prices a
// hold. So the chip bar is the larger of PassThreshold and that share of the
// gap, when that pick is worth ChipGapPickRatio times the attacker or more,
// and PassThreshold otherwise. It is capped at HeldPickMargin: a hit that
// costs more is no chip, however much better the held pick is (bestPickOf
// weighs those).

// ChipGapPickRatio is how many times the attacker's price the card's best
// held pick must be worth before chipBar weighs the gap. An attacker priced
// near the best pick is a target in its own right: a 6/6 Wurm attacking
// beside a held 6/6 flying Dragon is answered now (held_pick_test.go). In
// judged127's window the held pick was 1.85 times the attacker.
const ChipGapPickRatio = 1.5

// chipBar is the most an attacker's hit may cost the bot and still be a
// chip attack, for the removal cast m priced v.
func (p *Policy) chipBar(st *state, m legal.Move, v float64) float64 {
	bar := p.cfg.PassThreshold
	if !p.cfg.ChipBarHeldGap || !p.cfg.KeepBestPick || m.Kind != legal.KindCast {
		return bar
	}
	best, ok := st.heldPickBest[decode[castParams](m.Params).InstanceID]
	if !ok || best.value < ChipGapPickRatio*v {
		return bar
	}
	return max(bar, min(holdRemovalShare*(best.value-v), HeldPickMargin))
}
