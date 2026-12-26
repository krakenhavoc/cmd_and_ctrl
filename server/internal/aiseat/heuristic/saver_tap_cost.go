package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// saver_tap_cost.go — #8518 (Config.TapCostKeepsSavers): a saver's tap is
// not spent as another activation's cost.
//
// #7538 (attack_keeps_savers.go) keeps Mother of Runes home and #8454
// (saver_idle_tap.go) keeps her own grant for a save, both because a
// tapped creature can't pay a {T} cost (CR 602.5a) and she untaps only in
// her controller's untap step (CR 502.3). An activation whose cost taps
// her (crew, CR 702.122a; waterbend; "tap an untapped creature you
// control") was charged only her attack and her block (tapCreatureCost,
// tapKeepExtra), never her save: at 40 life the bot crewed a 3/3 flying
// Vehicle with her for +0.60, and she protected nothing for the turn
// cycle.
//
// With the switch on, such an activation is priced at emptyActivation,
// below a pass, so a crew with another creature, if one is offered, is
// taken instead. It keeps its ordinary price:
//
//   - on the bot's turn, where an all-in swing kills a seat (lethalPush),
//     or the crewed Vehicle's own attack is priced as lethal: the kill is
//     worth more than any save, as #7538 has it;
//   - on an opponent's turn, once a creature attacks the bot: a crewed
//     blocker may be what keeps it alive, and tapKeepExtra prices that;
//   - where the saver dies in this combat anyway (diesThisCombat).
//
// The activation's own source is the {T} of its own row, which #8454
// judges.

// tapCostTakesSaver reports whether m's cost taps one of the bot's
// untapped savers, other than m's source, outside the windows above.
func (p *Policy) tapCostTakesSaver(st *state, m legal.Move) bool {
	if !p.cfg.TapCostKeepsSavers || m.Kind != legal.KindActivate {
		return false
	}
	cp := decode[activateParams](m.Params)
	saver := false
	for _, ids := range [][]string{cp.CrewIDs, cp.WaterbendIDs, cp.TapIDs} {
		for _, id := range ids {
			c := st.bf[id]
			if c == nil || id == cp.SourceCardID || c.Tapped || c.Controller != st.me || !tapSaver(c) || p.diesThisCombat(st, c) {
				continue
			}
			saver = true
		}
	}
	if !saver {
		return false
	}
	if st.myTurn {
		// A crew whose Vehicle's own attack is lethal (attackValue's
		// LethalBonus) is that kill.
		if src := st.bf[cp.SourceCardID]; src != nil && len(cp.CrewIDs) > 0 {
			if cv, ok := p.crewAttackValue(st, src, rowAt(src, cp.AbilityIndex)); ok && cv >= p.cfg.LethalBonus {
				return false
			}
		}
		for _, o := range st.opps {
			if p.lethalPush(st, o) {
				return false
			}
		}
		return true
	}
	for i := range st.view.Battlefield.Cards {
		if st.view.Battlefield.Cards[i].AttackingTarget == st.me {
			return false
		}
	}
	return true
}
