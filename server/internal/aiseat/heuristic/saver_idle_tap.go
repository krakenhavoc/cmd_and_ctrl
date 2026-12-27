package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// saver_idle_tap.go — #8454 (Config.SaverHoldsIdleTap): a saver's {T}
// grant is spent only where it does something now.
//
// A saver (tapSaver: Mother of Runes, Giver of Runes) pays its {T} cost
// once per turn cycle: it untaps only in its controller's untap step
// (CR 502.3), and a tapped permanent can't pay a {T} cost again (CR
// 602.5a). #7538 (attack_keeps_savers.go) keeps her from attacking for
// that reason, but her own activation was still taken for nothing. On
// its own turn the bot tapped her in the declare-attackers step to give
// a flier protection from a colour no seat could block it with, at
// +0.20 under #4302's "spare mana in combat" bar, and once in its main
// phase at +0.60. judged90, seed 8990101 round 5: Mother of Runes gave
// Aurelia protection from blue in the precombat main phase; on the next
// seat's turn Blasphemous Act killed both, and Mother, still tapped,
// could not give Aurelia protection from red.
//
// With the switch on, such an activation whose every pick is the bot's
// own permanent and every grant gains nothing now is priced at
// emptyActivation, below a pass. A grant gains something when it
//
//   - saves the pick from what the stack would do to it, or from the
//     combat damage it would take (grantSave, grant_save.go and
//     combat_grant.go), or
//   - is protection from a colour, on the bot's turn after its attackers
//     are declared and before blockers are, on an attacker, that shuts
//     out every creature its defender could block it with
//     (protectionAgainst, protection_evasion.go). In seed 8990101's main
//     phase the grant did shut out Gonti, flying in Winged Boots, but
//     Aurelia then attacked another seat: before attackers the grant
//     waits for the attack.
//
// An activation the gate can't read (no declared benefit entry, a grant
// with no pump) is left to the ordinary pricing.

// idleSaverTap reports whether m is a saver's {T} grant that gains
// nothing now.
func (p *Policy) idleSaverTap(st *state, m legal.Move) bool {
	if !p.cfg.SaverHoldsIdleTap || m.Kind != legal.KindActivate {
		return false
	}
	cp := decode[activateParams](m.Params)
	src := st.bf[cp.SourceCardID]
	if src == nil || src.Controller != st.me || !tapSaver(src) {
		return false
	}
	row := activatedRow(src, cp.AbilityIndex)
	if row == nil || !row.TapCost || row.SacrificeSelf {
		return false
	}
	picks, entries := st.temporaryPicks(m, p.cfg.PriceXPumps)
	if len(picks) == 0 {
		return false
	}
	for i, t := range picks {
		c, e := st.bf[t.ID], entries[i]
		if c == nil || e == nil || c.Controller != st.me || e.UntilEndOfTurn != targetBenefit || e.Pump == nil {
			return false
		}
		if _, ok := p.grantSave(st, c, e.Pump); ok {
			return false
		}
		// #8610 (saver_evasion_kill.go): evasion counts only where the
		// attack it joins can kill.
		if st.grantEvadesBlockers(c, e.Pump) && !p.evasionShortOfKill(st, c) {
			return false
		}
	}
	return true
}

// grantEvadesBlockers reports whether a protection grant in pump, made
// now, keeps every creature that could block c at its defender from
// blocking it: on the bot's turn, with c attacking and blockers not yet
// declared. Before c attacks the grant waits: the bot gets priority in
// the declare-attackers step after its attackers are declared (CR
// 508.2), with the defender then known. A grant that opens a kill
// before attackers is protectionOpensKill's, which decides without
// pricing.
func (st *state) grantEvadesBlockers(c *protocol.CardView, pump *protocol.PumpView) bool {
	if !st.protectionEvades || !st.myTurn || st.step != "declare_attackers" || c.AttackingTarget == "" ||
		!slices.Contains(pump.Keywords, "protection") {
		return false
	}
	def := c.AttackingTarget
	if pw := st.bf[def]; pw != nil {
		def = pw.Controller
	}
	return st.protectionAgainst(c, pump, def) != c
}
