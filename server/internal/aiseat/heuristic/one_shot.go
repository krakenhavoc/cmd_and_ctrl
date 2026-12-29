package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// one_shot.go is #6759's Config.CrackOneShots: a permanent whose only use
// is to sacrifice itself (Wayfarer's Bauble's "{2}, {T}, Sacrifice
// Wayfarer's Bauble: Search your library for a basic land card, put it
// onto the battlefield tapped", a Clue's draw) is cracked when the turn's
// mana is otherwise unused.
//
// A row that sacrifices its own source pays for the source
// (selfSacrificeCost): its board value, 1.20 for the Bauble. The Bauble's
// one land is worth 1.00 once the hand's deficit is closed, so the row
// priced −0.20 (−0.60 in the arena's logs) in every window, the end step
// before the bot's turn with the mana unused among them. It was cast in
// 94 seat-games and activated in 21. But a permanent that does nothing
// on the battlefield except this activation is worth no more than the
// activation: keeping it only keeps the option to crack it later. The
// one thing waiting buys is the mana, for a cast or an instant held up.
//
// So with the switch on, a one-shot source sacrificed by its own row
// costs nothing in ADR 0126 §5's leftover windows (the end step before
// the bot's turn and its own last main phase, with an empty stack),
// where the mana the row spends would otherwise go unused. In every
// other window it keeps its board value, so the Bauble does not eat the
// mana an instant or a cast wants.
//
// A one-shot source is a noncreature, nonland permanent of the bot's
// own, not a commander and attached to nothing, with no mana ability, no
// triggered or static row, and every activated row sacrificing it. A
// creature (Burnished Hart) is a blocker as well, and its land search is
// ramp_curve.go's business; a Treasure's mana ability is a mana source.

// oneShotSource reports whether c is a permanent whose only use is a row
// that sacrifices it (see the file comment).
func (st *state) oneShotSource(c *protocol.CardView) bool {
	if c == nil || c.Controller != st.me || c.IsCommander || isLand(c) || isCreature(c) ||
		len(c.ManaAbilities) > 0 || len(c.ActivatedAbilities) == 0 || c.AttachedTo != nil {
		return false
	}
	for i := range c.ActivatedAbilities {
		if !c.ActivatedAbilities[i].SacrificeSelf {
			return false
		}
	}
	for i := range c.AbilityRows {
		if c.AbilityRows[i].Kind != "activated" {
			return false
		}
	}
	return true
}

// crackedFree reports whether giving up src to its own row costs nothing
// here: a one-shot source in a leftover window (Config.CrackOneShots), or
// wherever the mana it takes is idle (Config.IdleManaNow, idle_mana.go,
// floating_crack.go).
func (p *Policy) crackedFree(st *state, src *protocol.CardView) bool {
	if p.cfg.OneShotAnswersWait && st.oneShotAnswer(src) {
		// #6719: an answer kept on the battlefield waits for its threat.
		return false
	}
	// #10089 (floating_crack.go): or with floating mana that empties
	// unspent.
	return p.cfg.CrackOneShots && st.oneShotSource(src) && (st.leftover || p.idleCrack(st, src) || p.floatingCrack(st, src))
}

// oneShotAnswer reports whether c's sacrifice-itself row is an answer: it
// targets a permanent an opponent controls, and declares no benefit for
// its pick (Config.OneShotAnswersWait, #6719). Seal of Cleansing is the
// case: "Sacrifice this enchantment: Destroy target artifact or
// enchantment." The Bauble's land and a Clue's card are the same whenever
// the row is made, so the mana a leftover window would waste is all that
// waiting buys, and cracking it there is free. An answer's worth is its
// target, and a later window may offer a better one; the Seal kept is the
// option to answer that threat. Cracked as free in the bot's turn-2 main
// phase, the Seal went at an opponent's Talisman of Curiosity
// (judged-c5463711-258-s0, the pin held it). So such a row pays its
// source's board value (selfSacrificeCost) in every window, as any
// targeted row does, and is taken only when its pick is worth more.
func (st *state) oneShotAnswer(c *protocol.CardView) bool {
	if c == nil {
		return false
	}
	for i := range c.ActivatedAbilities {
		r := &c.ActivatedAbilities[i]
		if !r.SacrificeSelf || r.LegalTargets == nil || r.LegalTargets.Beneficial {
			continue
		}
		for _, id := range r.LegalTargets.Cards {
			if t := st.bf[id]; t != nil && t.Controller != st.me {
				return true
			}
		}
	}
	return false
}

// oneShotCrack reports whether m is a one-shot source's row made where it
// costs nothing (crackedFree). decideGeneral takes it like a mana sink:
// only when nothing else clears its bar, so it spends what the other
// moves leave (Thrill of Possibility first, then the Bauble). A spare
// land that draws a card is taken the same way (cash_draw_land.go, #6765).
func (p *Policy) oneShotCrack(st *state, m legal.Move) bool {
	if m.Kind != legal.KindActivate {
		return false
	}
	src := st.bf[decode[activateParams](m.Params).SourceCardID]
	return p.crackedFree(st, src) || p.cashesDrawLand(st, src)
}
