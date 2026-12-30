package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// surveil_growth.go is Config.SurveilGrowsBoard (#7150): an instant that
// surveils is worth the +1/+1 counters the bot's own "whenever you surveil"
// rows put down.
//
// With {U}{U} open after combat and nothing else to spend it on, the bot
// held Mission Briefing for an opponent's turn at +0.10, though the surveil
// grows Mirko, Obsessive Theorist and Dimir Spybug, and a creature it bins
// comes back at Mirko's own end step (judged-5581fc41-1075-s0).
//
// The counters are added only in the bot's own main phase and only when the
// mana is idle (idleAfter), because the card has other uses: Mission
// Briefing also casts an instant or sorcery back, which wants mana beside
// it. The creature the surveil may bin is not priced, since the bot cannot
// see its library.

// surveilGrowth is what the bot's `you_surveil` rows add to cast m of card.
func (p *Policy) surveilGrowth(st *state, m legal.Move, card *protocol.CardView) float64 {
	if !p.cfg.SurveilGrowsBoard || !st.sorcerySpeed || m.Cost == nil || m.Cost.Mana == "" || card == nil || card.Unimplemented ||
		card.Purpose == nil || card.Purpose.Surveil <= 0 || st.seat == nil || st.seat.Library.Count == 0 {
		return 0
	}
	counters := 0
	for _, b := range st.bfCards() {
		if b.Controller != st.me || b.Unimplemented || b.CantHaveCounters || !isCreature(b) {
			continue
		}
		for i := range b.AbilityRows {
			if r := &b.AbilityRows[i]; r.Kind == "triggered" && r.Purpose != nil && r.Purpose.Fires == "you_surveil" {
				counters += r.Purpose.SourceCounters
			}
		}
	}
	if counters == 0 || !p.idleAfter(st, m) {
		return 0
	}
	return float64(counters*st.counterMultiplier()) * (st.w.Power + st.w.Toughness)
}
