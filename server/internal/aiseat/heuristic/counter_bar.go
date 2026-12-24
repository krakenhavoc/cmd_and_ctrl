package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_bar.go is Config.CounterBarAtMe (#6657): a counter at an
// opponent's spell aimed at the bot clears PassThreshold, not
// InstantThreshold.
//
// InstantThreshold is higher than PassThreshold because holding an
// instant is a real option: the same removal is on offer next turn. A
// counter at a spell on the stack has no next turn for that spell, and
// what holding the counter for a later threat is worth is already priced
// by keepsCounter (counter_threat.go), which diverts a kept counter
// before any bar is read. Charging the instant bar on top counted the
// wait twice: in judged-b1ff2c1d-1510-s3 Force of Negation, pitching
// Counterspell, priced 1.35 at a Damnation that took the bot's commander
// Y'shtola and Baleful Strix while the others lost a 3/1, a 4/2 and a
// token, and the bot passed under the 1.50 bar.
//
// A counter qualifies when every target is an opponent's spell that is
// aimed at the bot: a declared sweep that costs it (sweepCostBy above
// zero), or a spell at the bot, its permanents or its spell on the
// stack. A counter at a permanent spell, a draw or a ramp spell keeps
// the instant bar: those are the spells it waits out for a threat.

// counterAtMe reports whether m is a counter whose every target is an
// opponent's spell aimed at the bot.
func (p *Policy) counterAtMe(st *state, m legal.Move) bool {
	if !p.cfg.CounterBarAtMe || !p.cfg.PriceCounterThreat || m.Kind != legal.KindCast {
		return false
	}
	cp := decode[castParams](m.Params)
	card := castFaceOf(st.castSource(cp.InstanceID), cp.Face)
	if card == nil {
		return false
	}
	targets := spellTargets(card, cp)
	if len(targets) == 0 {
		return false
	}
	for _, t := range targets {
		sc := st.stack[t.ID]
		if t.Kind != "card" || sc == nil || sc.Controller == st.me || !st.spellAimedAtMe(p.cfg, sc) {
			return false
		}
	}
	return true
}

// spellAimedAtMe reports whether c, a spell on the stack, is a declared
// sweep that costs the bot or targets the bot, a permanent of its or a
// spell of its.
func (st *state) spellAimedAtMe(cfg Config, c *protocol.CardView) bool {
	var item *protocol.StackItemView
	for i := range st.view.StackItems {
		if it := &st.view.StackItems[i]; it.SourceCardID == c.InstanceID && it.Kind == "spell" {
			item = it
			break
		}
	}
	if item == nil {
		return false
	}
	for _, p := range stackItemPurposes(c, item) {
		if p.Sweep != nil && st.sweepCostBy(cfg, p.Sweep, item.Controller, item.XValue) > 0 {
			return true
		}
	}
	for _, ref := range item.Targets {
		switch {
		case ref.Kind == "player":
			if ref.ID == st.me {
				return true
			}
		case st.bf[ref.ID] != nil:
			if st.bf[ref.ID].Controller == st.me {
				return true
			}
		case st.stack[ref.ID] != nil:
			if st.stack[ref.ID].Controller == st.me {
				return true
			}
		}
	}
	return false
}
