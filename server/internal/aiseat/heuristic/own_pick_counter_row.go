package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// own_pick_counter_row.go is Config.OwnPickCounterRow (#10065, bot317's
// seed 31700102 round 8, seq 875): a destroy or exile row whose cost
// removes a -1/-1 counter from its own source is not used on the team's
// own permanent for that counter.
//
// Wickerbough Elder's "{G}, Remove a -1/-1 counter from this creature:
// Destroy target artifact or enchantment." priced the bot's own Gruul
// Signet and its teammate's Treasure at +0.65 over passing. The loss was
// charged (−1.00, opponentsChoiceValue through own_removal_row.go), but
// the row also kept ActivateBase (+0.40) and the counter its cost removes
// was priced as a gain (+1.25, counterRemovalValue), so with nothing else
// on offer the bot gave up a lasting mana source for one +1/+1. With the
// switch on, a pick whose every target is a destructible permanent of the
// bot's own or its teammate's, on a row that destroys or exiles and
// returns nothing, is priced at the loss alone: the counter does not pay
// for it and the flat base is not added. An indestructible pick of a
// destroy row loses nothing and keeps its price, as does any pick at an
// opponent's permanent.

// ownPickCounterRowValue is the price of activation m when it is such a
// pick, the loss its targets cost; ok is false for any other move.
func (p *Policy) ownPickCounterRowValue(st *state, m legal.Move) (float64, bool) {
	if !p.cfg.OwnPickCounterRow || m.Kind != legal.KindActivate || m.Cost == nil {
		return 0, false
	}
	gain := false
	for _, c := range m.Cost.Counters {
		if c.Counter == "-1/-1" && c.N > 0 && c.CardID == m.Source {
			gain = true
		}
	}
	if !gain {
		return 0, false
	}
	cp := decode[activateParams](m.Params)
	src := st.bf[cp.SourceCardID]
	row := rowAt(src, cp.AbilityIndex)
	if src == nil || src.Controller != st.me || row == nil || !removalRowLabel(row.Label) || len(cp.Targets) == 0 {
		return 0, false
	}
	destroys := !strings.Contains(strings.ToLower(row.Label), "exile")
	for _, t := range cp.Targets {
		c := st.bf[t.ID]
		if t.Kind != "card" || c == nil || !(st.countsAsMine(c) || p.teamLossCard(st, c)) {
			return 0, false
		}
		if destroys && hasKeyword(c, "indestructible") {
			return 0, false
		}
	}
	return st.opponentsChoiceValue(p.cfg, st.me, cp.Targets), true
}
