package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"

// counter_wary_lethal.go is #10016's Config.CounterWaryReadsLethal: the
// counter play-around stands down when the opponents' next attack kills
// the bot.
//
// counterWary (ADR 0246) waits out open counter mana, or baits with a
// cheaper spell first, and stood down only at counterWaryLife (10) or
// less. judged131's seed 13110203 (round 9, seq 488) had selesnya at 14
// life facing about 22 power: it cast Parallel Lives as bait "before
// Rampaging Baloths, heuristic0 may hold a counter", left too little
// mana for the Baloths, and died the next turn. Waiting a turn for the
// real spell is worth nothing when there is no next turn.
//
// With the switch on, the play-around is skipped when heldLethalReach
// (fog_hold_blockers.go) reads the opponents' attack as lethal against
// the blockers that will be home: the same read a held fog makes. Not
// when the spell it would cast first is an answer (answerPurpose): the
// first measurement (seed 13110210, turn 8) had selesnya at 20 commander
// damage from Dragonlord Ojutai, and the "bait" was Swords to Plowshares
// at Ojutai. Standing down cast Myr Battlesphere instead and lost.

// lethalStandsDown reports whether counterWary stands down: the next
// attack kills the bot and the play it would make instead, moves[alt],
// is no answer.
func (p *Policy) lethalStandsDown(st *state, moves []legal.Move, alt int) bool {
	if !p.cfg.CounterWaryReadsLethal || !p.heldLethalReach(st) {
		return false
	}
	if alt >= 0 && alt < len(moves) {
		if c := st.castCard(decode[castParams](moves[alt].Params)); c != nil && answerPurpose(c) {
			return false
		}
	}
	return true
}
