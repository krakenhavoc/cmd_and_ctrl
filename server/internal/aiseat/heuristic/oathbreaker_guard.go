package heuristic

import (
	"fmt"
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// oathbreaker_guard.go is Config.SignatureBeforeOathbreakerExit (#8690,
// #8522, ADR 0249): the bot's own signature spell is cast before a loyalty
// activation that takes its Oathbreaker to 0.
//
// A planeswalker with no loyalty counters is put into its owner's
// graveyard (CR 704.5i), and an Oathbreaker goes to the command zone
// instead (rule 906.10). From then on its signature spell can't be cast
// (rule 906.11) until the Oathbreaker is cast again, at its tax. The bot
// priced the activation alone, so a signature spell it was holding for
// an opponent's turn was locked by its own activation. Seed 85631 round
// 7 (Elspeth / Tezzeret / Liliana / Kenrith): Rowan Kenrith on 2 used
// his −2 (+4.58) while the bot held Lightning Bolt, castable from the
// command zone at a creature (+7.20), for an opponent's turn. Rowan went
// home and the Bolt with him, unused.
//
// With the switch on, when the decision is such an activation and the
// window offers a cast of the bot's signature spell from the command
// zone that clears the window's bar, the best such cast is made first.
// The activation is offered again in the next window, with the spell
// back in the command zone at its new tax: it is cast again first only
// while that cast still clears the bar. The rewrite is left alone when:
//
//   - the decision is part of a turn plan (its mana and order are
//     planned);
//   - the bot has another Oathbreaker on the battlefield whose colours
//     cover the spell's, so the spell may stay castable (partners pair
//     by colour identity, ADR 0249 §8; the pairing is not on the wire).

// signatureBeforeExit returns the cast of the bot's signature spell to
// make before d, an activation that takes the bot's Oathbreaker to 0
// loyalty.
func (p *Policy) signatureBeforeExit(st *state, moves []legal.Move, d aiseat.Decision, plan []aiseat.PlanMember) (aiseat.Decision, bool) {
	if !p.cfg.SignatureBeforeOathbreakerExit || len(plan) > 0 || d.Index < 0 || d.Index >= len(moves) || len(st.generalVals) != len(moves) {
		return d, false
	}
	m := moves[d.Index]
	if m.Kind != legal.KindActivate || m.Cost == nil || m.Cost.Loyalty >= 0 {
		return d, false
	}
	src := st.bf[m.Source.String()]
	if !ownOathbreaker(st, src) || src.Counters["loyalty"]+m.Cost.Loyalty > 0 {
		return d, false
	}
	bar := p.cfg.PassThreshold
	if !st.sorcerySpeed {
		bar = p.cfg.InstantThreshold
	}
	best := -1
	for i := range moves {
		c := moves[i]
		if c.Kind != legal.KindCast || st.generalVals[i] <= bar || (best >= 0 && st.generalVals[i] <= st.generalVals[best]) {
			continue
		}
		cp := decode[castParams](c.Params)
		if cp.FromZone != "command" {
			continue
		}
		card := st.castCard(cp)
		if card == nil || !card.IsSignatureSpell || !card.IsCommander || card.Owner != st.me || keptCastable(st, src, card) {
			continue
		}
		best = i
	}
	if best < 0 {
		return d, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("%s before its Oathbreaker leaves (+%.2f); %s", moves[best].Label, st.generalVals[best], d.Reason)}, true
}

// ownOathbreaker reports whether c is an Oathbreaker the bot owns and
// controls on the battlefield.
func ownOathbreaker(st *state, c *protocol.CardView) bool {
	return c != nil && c.IsCommander && !c.IsSignatureSpell && !c.IsToken && c.Owner == st.me && c.Controller == st.me && isType(c, "planeswalker")
}

// keptCastable reports whether the bot keeps another Oathbreaker on the
// battlefield whose colours cover spell's, once leaving has gone.
func keptCastable(st *state, leaving, spell *protocol.CardView) bool {
	for _, c := range st.bfCards() {
		if c.InstanceID == leaving.InstanceID || !ownOathbreaker(st, c) {
			continue
		}
		covers := true
		for _, col := range spell.Colors {
			covers = covers && slices.Contains(c.Colors, col)
		}
		if covers {
			return true
		}
	}
	return false
}
