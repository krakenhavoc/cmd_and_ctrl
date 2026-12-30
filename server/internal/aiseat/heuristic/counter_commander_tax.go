package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// counter_commander_tax.go is Config.CounterCommanderAtTax (#9128): a
// counter at an opponent's commander spell is priced as the bot's removal
// prices the same commander once it has landed.
//
// bot253's counterspell audit (24 four-seat games, round 11): 13 of 95
// counters went at commander spells, priced at the commander's whole body
// times the seat boost. Counterspell went at Tatyova, Benthic Druid three
// times at +7.42, Mana Drain at Y'shtola at +12.30, Counterspell at Atraxa
// at +11.10. A countered commander goes to the command zone (CR 903.9a)
// and is cast again for {2} more (CR 903.8), the same as a destroyed one.
// commanderRemovalValue (net_removal.go, #2679) holds the bot's removal at
// such a commander to min(body, 2 × CommanderTax + DamageToOpponent ×
// power + one engine turn); the counter had no cap.
//
// The rule proposed on #9128: a counter at a commander spell and a kill
// spell at the same commander on the battlefield are one answer, so they
// share one price and one bar. With the switch on:
//
//   - the body (permanentValue, plus an Aura's grant, an edict engine's
//     take and, under Config.CounterReadsYield, what its rows would yield
//     its caster) is capped by commanderRemovalValue, which already counts
//     one turn of the commander's engine: the rest of the yield comes back
//     with it, as it does after a removal;
//   - the seat boost (answerBoost, the leader's) is applied after, as the
//     removal price applies removalSeatBoost (the same boost), so the
//     table leader's commander is still the first one answered;
//   - KeepCounterThreat's bar is unchanged: it is KeepAnswerThreat's 4.0.
//
// It is off in DefaultConfig: 48 blue-table games against it off were
// 23 / 48 (34.5–61.7%), deals 1 for it and 2 against, so it is left for
// the owner's call on the issue.
//
// The caster's mana for the turn is not credited: every counter takes it,
// and counterThreatOf credits it for no other spell. A commander the bot
// owns (stolen back by an opponent) keeps the uncapped body, as the
// removal cap leaves it.

// counterCommanderBody is the body of opponent's spell c as a counter
// prices it: capped at the commander removal price when c is an opposing
// commander and the switch is on, else body.
func (st *state) counterCommanderBody(cfg Config, c *protocol.CardView, body float64) float64 {
	if !cfg.CounterCommanderAtTax || c == nil || !c.IsCommander {
		return body
	}
	return st.commanderRemovalValue(cfg, c, body)
}
