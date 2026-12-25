package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// counter_wary_bait.go is Config.BaitPassesWaitTest (#8142): a bait that
// is itself a key spell meets ADR 0246's wait test before counterWary
// casts it.
//
// counterWary's bait was any cheaper cast that cleared the pass bar. A
// key spell was skipped only if it cost as much as the key spell or more,
// so a cheaper key spell, the commander included, went first into the
// same counter mana without the test counterWary would have put it to as
// the decision. In seed 10702003 (bot107), turn 6, heuristic2 cast Satya,
// Aetherflux Genius from the command zone as bait before Blaster Hulk at
// a 79% risk. heuristic3 countered it with Flare of Denial, so it cost
// two more the next time. At that risk the wait test holds Satya itself.
// In 32 games, 6 of 78 bait casts were the commander from the command
// zone, and others were key spells from hand: Sheoldred, the Apocalypse
// before Austere Command at 73%, Teferi, Master of Time before Consecrated
// Sphinx at 78%.
//
// With the switch on, a bait that is a key spell is skipped when the wait
// test says it would wait: its cast now, (1 − r)·v less r times a
// commander's extra tax, is worth less than a turn later. It is not
// skipped once it has waited counterMaxWaits turns, since then it would
// be cast anyway. Off (the baseline and the arena's
// `heuristic-without:BaitPassesWaitTest`), every cheaper cast is bait.

// counterWaitTest is ADR 0246 decision 3's wait test for a key spell
// priced v at the table's risk: its value cast now, a turn later, and
// whether the later cast is worth more. A commander from the command zone
// adds the tax a countered cast adds (CR 903.8).
func (p *Policy) counterWaitTest(risk, v float64, commander bool) (now, later float64, wait bool) {
	extra := 0.0
	if commander {
		extra = 2 * p.cfg.SpellPerMana
	}
	now = (1-risk)*v - risk*extra
	later = counterWaitShare * v * (1 - risk*counterWaitRiskShare)
	return now, later, later > now
}

// keyWouldWait reports whether key spell card, priced v, would wait at
// the table's risk if it were the decision.
func (p *Policy) keyWouldWait(st *state, card *protocol.CardView, risk, v float64, commander bool) bool {
	if m := p.counterSeen; m != nil && m.waits[card.Name] >= counterMaxWaits && m.waitTurn[card.Name] != st.turn {
		return false
	}
	_, _, wait := p.counterWaitTest(risk, v, commander)
	return wait
}
