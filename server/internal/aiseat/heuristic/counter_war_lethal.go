package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_war_lethal.go is Config.CounterWarGuardsLethal (#6770, bot241's
// stack-response audit): a counter that protects the spell the bot cast as
// this turn's kill is never kept.
//
// CounterWarByStake (counter_war_stake.go) keeps a counter in a war when the
// bot's spell it would save is worth less than the keep bar, and prices a
// sorcery that is not a sweep at SpellPerMana a mana. A team pump cast as
// lethalLine's kill is worth the game, not five mana. In seed 2410004
// (curated, esper-control, izzet-spellslinger, simic-ramp,
// mono-black-aristocrats; game 5, turn 7) simic-ramp cast Overrun as
// "lethal line: Overrun kills heuristic3 (24 to spare)", esper-control
// answered with Force of Negation, and the bot passed with Counterspell and
// eleven untapped lands: "hold for an opponent's turn: Cast Counterspell
// targeting Force of Negation (+3.00)". The kill was lost.
//
// With the switch on, lethalLine's cast is remembered for the turn, and a
// counter at an opponent's spell that targets it is not kept.

// noteLethalCast remembers the spell decision d casts for lethalLine.
func (p *Policy) noteLethalCast(st *state, moves []legal.Move, d aiseat.Decision) {
	if !p.cfg.CounterWarGuardsLethal || d.Index < 0 || d.Index >= len(moves) || moves[d.Index].Kind != legal.KindCast {
		return
	}
	id := decode[castParams](moves[d.Index].Params).InstanceID
	if id == "" {
		return
	}
	h := p.lethalThisTurn
	if h == nil || h.seat != st.me || h.turn != st.view.Turn.Seq {
		h = &turnHolds{seat: st.me, turn: st.view.Turn.Seq, ids: map[string]bool{}}
		p.lethalThisTurn = h
	}
	h.ids[id] = true
}

// warGuardsLethal reports whether opponent's spell sc targets a spell of
// the bot's that lethalLine cast this turn.
func (p *Policy) warGuardsLethal(st *state, sc *protocol.CardView) bool {
	h := p.lethalThisTurn
	if !p.cfg.CounterWarGuardsLethal || h == nil || h.seat != st.me || st.view == nil || h.turn != st.view.Turn.Seq {
		return false
	}
	item := st.spellItemOf(sc)
	if item == nil {
		return false
	}
	for _, ref := range item.Targets {
		if c := st.stack[ref.ID]; c != nil && c.Controller == st.me && h.ids[c.InstanceID] {
			return true
		}
	}
	return false
}
