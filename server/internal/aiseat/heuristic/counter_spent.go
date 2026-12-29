package heuristic

// counter_spent.go is Config.CounterRiskSpent (#9957): ADR 0246's counter
// risk is the chance a counter is spent on the key spell, not only the
// chance one is held.
//
// counterChance estimates the chance an opponent holds a counter it can
// cast now, from its hand size, its open blue mana and the counters it
// has shown. The key-spell rule then reads that chance as the chance the
// spell is countered. Those are different numbers: a seat holding a
// counter keeps it for the spell that matters most to it, and a
// four-seat table casts more than one key spell a round. In bot302's 52
// four-seat heuristic games (round 11, seeds 302100–302107, 302200–302207,
// 302300–302311, 302400–302411 and 302500–302511), the bot cast 474 key
// spells from hand or the command zone into a table risk above zero. The
// estimate summed to 85.8 expected counters, and 29 of those spells were
// countered: about a third (0.34). The risk at or above the 0.40 bar, 21
// casts at a mean 0.53, was met by 4 counters (19%). Of the 23 key spells
// the rule held for a later turn, 15 were cast later and not countered,
// 1 was countered, and 7 were never cast before the game ended.
//
// With the switch on, counterChance's estimate is scaled by
// counterSpentShare before the table's risk is combined. A counter the bot
// knows is in a hand (ReadKnownCounters, counter_known.go) keeps its own
// share, which already prices the chance it is kept. Off (the baseline
// and the arena's `heuristic-without:CounterRiskSpent`) the held chance is
// the risk, as before.

// counterSpentShare is the share of the held-counter chance that meets
// the bot's key spell: 29 counters against 85.8 expected in bot302's
// measurement above.
const counterSpentShare = 0.35

// counterSpent is the chance a counter held with chance held is spent on
// the bot's key spell.
func (p *Policy) counterSpent(held float64) float64 {
	if !p.cfg.CounterRiskSpent {
		return held
	}
	return held * counterSpentShare
}
