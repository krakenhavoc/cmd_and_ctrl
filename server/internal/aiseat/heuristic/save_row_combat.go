package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// save_row_combat.go is Config.SaveRowsSaveCombatDeaths (#8491): an activation
// that keeps its controller's creatures through combat damage is worth
// the creatures that combat would kill.
//
// #8204 (shield_combat_deaths.go) priced a shield SPELL that declares
// `survive` by the bot's creatures dying in combat once blockers are
// declared. The activated rows that do the same, Selfless Spirit's
// "Sacrifice this creature: Creatures you control gain indestructible
// until end of turn" among them, are answer-only rows (defensiveAnswerOnly)
// and still waited for a stack item: "defensive answer: nothing on the
// stack to answer". In bot176's audit games the bot passed with Selfless
// Spirit untapped while Adeline and eleven other blockers died (seed
// 1763011 round 8), while Adeline 18/7 died blocking Ghalta (1762008
// round 9), and while Teysa Karlov died blocking (1760007 round 5).
//
// With the switch on, in the declare-blockers and first-strike-damage
// steps with an empty stack, a row that declares `survive` with a Saves
// class and not `prevent` is worth the value of each of the bot's
// creatures in that class that combatDeath says dies to the combat
// damage still to come, its source left out when the row sacrifices it.
// The row's own costs are charged as before (valueOf).

// saveRowCombatValue is what row r of the bot's src saves from this
// combat's damage, and true when it saves something.
func (p *Policy) saveRowCombatValue(st *state, src *protocol.CardView, r *protocol.ActivatedAbilityView) (float64, bool) {
	if !p.cfg.SaveRowsSaveCombatDeaths || src == nil || r == nil || src.Controller != st.me || len(st.view.StackItems) > 0 {
		return 0, false
	}
	pv := r.Purpose
	if pv == nil || pv.Saves == nil || !pv.Declares("survive") || pv.Declares("prevent") {
		return 0, false
	}
	switch st.step {
	case "declare_blockers", "first_strike_damage":
	default:
		return 0, false
	}
	saved := 0.0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || !isCreature(c) || !sweepClassHolds(c, pv.Saves.Matches) {
			continue
		}
		if r.SacrificeSelf && c.InstanceID == src.InstanceID {
			continue
		}
		if _, _, dies := combatDeath(st, c); dies {
			saved += st.permanentValue(c)
		}
	}
	return saved, saved > 0
}
