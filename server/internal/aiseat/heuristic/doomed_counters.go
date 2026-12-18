package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// doomed_counters.go is #6682's Config.DoomedCounters: counters a cost
// removes from a permanent the bot is about to lose are charged only for
// the share of the permanent it would keep.
//
// costValue charged each removed counter at counterRemovalValue (the
// creature's power and toughness, the whole creature for the last one)
// whatever the stack was about to do to it, and dyingAnywayEligible
// refused every move whose cost removes counters. So a Walking Ballista
// with Vindicate or Incinerate on the stack at it passed (−2.52), and
// its counters died with it. Shooting every counter off a Ballista that
// is about to die is the textbook play.
//
// With the switch on (and PriceAnswers, whose dyingAnyway reads the
// stack), a counter removed from a permanent dying with probability d
// costs (1 − d) of its price, as a sacrifice of it does
// (selfSacrificeCost), and a move whose only non-mana costs are such
// counters or such sacrifices gets ADR 0126 §7's dying-anyway bar.

// doomedShare is the chance the bot loses c anyway, which a counter cost
// paid from it does not spend (Config.DoomedCounters); zero when the
// switch is off.
func (p *Policy) doomedShare(st *state, c *protocol.CardView) float64 {
	if !p.cfg.DoomedCounters || !p.cfg.PriceAnswers || c == nil {
		return 0
	}
	return p.dyingAnyway(st, c)
}

// doomedFire reports whether m spends counters from a permanent the bot
// is about to lose, on the source's own row, at nothing of the bot's
// own: no target is the bot or a permanent it controls (Config.
// DoomedCounters). Such a move is a use of what would otherwise be lost
// for nothing, so decideGeneral takes it above DoomedCounterBar, below
// the dying-anyway bar: Walking Ballista's ping at an opponent on 40
// life prices about −0.05 (one opponent's damage helps the other two in
// ScoreEval), and the counter dies with it otherwise. A ping at an
// opponent's 2/2 that does not kill prices lower than the ping at a
// player, so the best of them still wins.
func (p *Policy) doomedFire(st *state, m legal.Move) bool {
	if !p.cfg.DoomedCounters || !p.cfg.PriceAnswers || m.Kind != legal.KindActivate || m.Cost == nil || len(m.Cost.Counters) == 0 {
		return false
	}
	if !p.dyingAnywayEligible(st, m) {
		return false
	}
	ap := decode[activateParams](m.Params)
	for _, cp := range m.Cost.Counters {
		if cp.CardID.String() != ap.SourceCardID {
			return false
		}
	}
	for _, t := range ap.Targets {
		switch t.Kind {
		case "player":
			if t.ID == st.me {
				return false
			}
		default:
			if c := st.bf[t.ID]; c == nil || c.Controller == st.me {
				return false
			}
		}
	}
	return true
}
