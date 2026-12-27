package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// host_leaves.go is Config.PriceLeavingHosts (#7865): an Equipment or a
// buff Aura on one of the bot's creatures that a delayed trigger takes away
// before its next turn is worth this turn's attack, and nothing after it.
//
// Seed 7862001, turn 11: after combat the bot paid three equips to move
// Basilisk Collar, Skullclamp and Swiftfoot Boots onto the token Echoing
// Assault made, which its own trigger sacrificed at the end step. Every
// host rule compares bodies, and the token's was the best one. The server
// now sends what such a trigger removes (delayed_triggers[].removes).
//
//   - The lasting part of a host's gain is dropped (attachHostGain), so
//     a creature that stays outranks it unless the attack says otherwise.
//   - An equip onto it, first or a move, is idle when the attachment does
//     nothing for an attack still to come this turn. One that does keeps its
//     price.
//   - A buff Aura cast on it is declined on the same test, and otherwise is
//     worth the attack alone, as a pump until end of turn is
//     (temporary_effect.go): the card goes with the creature.
//
// An attachment that pays when its host dies (Skullclamp) keeps its price
// on a creature that will be sacrificed, and so does an Aura with a trigger
// of its own (Rancor comes back to hand).

// leavesThisTurn is how a waiting delayed trigger takes c off the
// battlefield later this turn: "sacrifice", "exile", "hand", or "" when
// nothing on the wire says it goes.
func (st *state) leavesThisTurn(cfg Config, c *protocol.CardView) string {
	if !cfg.PriceLeavingHosts {
		return ""
	}
	return st.leavingHow(c)
}

// leavingHow is leavesThisTurn without its switch: how a waiting delayed
// trigger takes c off the battlefield later this turn, or "".
func (st *state) leavingHow(c *protocol.CardView) string {
	if c == nil || st.view == nil {
		return ""
	}
	for i := range st.view.DelayedTriggers {
		dt := &st.view.DelayedTriggers[i]
		if dt.Removes == nil || (dt.At != "end" && dt.At != "end_combat" && dt.At != "cleanup") {
			continue
		}
		if slices.Contains(dt.Removes.Cards, c.InstanceID) {
			return dt.Removes.How
		}
	}
	return ""
}

// lastingOn is lasting, what an attachment adds to host's body, or nothing
// when host leaves this turn (attachHostGain).
func (st *state) lastingOn(cfg Config, host *protocol.CardView, lasting float64) float64 {
	if st.leavesThisTurn(cfg, host) != "" {
		return 0
	}
	return lasting
}

// leavingHostAttack is what src does for the attack the bot's creature host
// makes this turn. some is false when it does nothing: the attack is over,
// host can't make one, or src's rows all read and none improves it. When a
// row does not read, some is true with a zero gain.
func (p *Policy) leavingHostAttack(st *state, src, host *protocol.CardView) (gain float64, some bool) {
	g, read := readAttachGrant(src)
	if read {
		n := g.newOn(host)
		if gain, _ = p.pumpAttackGain(st, host, &n.pump); gain > 0 {
			return gain, true
		}
		if !slices.ContainsFunc(src.AbilityRows, func(r protocol.AbilityRowView) bool {
			return r.Kind == "triggered" || r.Kind == "static" && !attachRowReads(r.Label)
		}) {
			return 0, false
		}
	}
	hasty := slices.Contains(g.pump.Keywords, "haste") || grantsHaste(src)
	toCome := st.myTurn && (st.step == "precombat_main" || st.step == "begin_combat") &&
		!host.Tapped && (!host.SummoningSick || hasty) && !hasKeyword(host, "defender")
	attacking := host.AttackingTarget != "" && (st.step == "declare_attackers" || st.step == "declare_blockers")
	return 0, toCome || attacking
}

// idleOnLeavingHost reports an equip of src onto one of the bot's
// creatures that leaves this turn with nothing left for it to do there.
func (p *Policy) idleOnLeavingHost(st *state, src *protocol.CardView, cp activateParams) bool {
	if !p.cfg.PriceLeavingHosts || src == nil || src.Controller != st.me {
		return false
	}
	row := rowAt(src, cp.AbilityIndex)
	if row == nil || !(row.Equip || row.Reconfigure) {
		return false
	}
	host := equipTarget(st, cp)
	if host == nil || host.Controller != st.me {
		return false
	}
	how := st.leavesThisTurn(p.cfg, host)
	if how == "" || how == "sacrifice" && paysOnHostDeath(src) {
		return false
	}
	_, some := p.leavingHostAttack(st, src, host)
	return !some
}

// paysOnHostDeath reports an Equipment that draws when its host dies.
func paysOnHostDeath(src *protocol.CardView) bool {
	_, _, ok := clampRows(src)
	return ok
}

// leavingAuraValue is the whole price of a buff Aura cast at one of the
// bot's creatures that leaves this turn. False when it does not apply.
func (p *Policy) leavingAuraValue(st *state, card *protocol.CardView, targets []targetRef) (float64, string, bool) {
	if !p.cfg.PriceLeavingHosts || auraPurposeOf(card) != auraBenefit || len(targets) != 1 || targets[0].Kind != "card" {
		return 0, "", false
	}
	host := st.bf[targets[0].ID]
	if host == nil || host.Controller != st.me || !isCreature(host) || st.leavesThisTurn(p.cfg, host) == "" {
		return 0, "", false
	}
	if slices.ContainsFunc(card.AbilityRows, func(r protocol.AbilityRowView) bool { return r.Kind == "triggered" }) {
		return 0, "", false
	}
	gain, some := p.leavingHostAttack(st, card, host)
	if !some {
		return tapsNoneDeclined, "cast declined: the creature it enchants leaves this turn", true
	}
	if gain == 0 {
		// A row that does not read: leave the price alone.
		return 0, "", false
	}
	return gain, "cast on a creature that leaves this turn, for its attack", true
}
