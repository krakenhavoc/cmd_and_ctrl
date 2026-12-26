package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// stack_attack_pump.go is Config.ReadsStackAttackPumps (#8217): in an
// opponent's declare attackers step, an attack trigger of theirs still on
// the stack whose row declares a TeamPump is added to the attackers it
// reaches, as attackShieldSave reads the attack at the bot.
//
// Seed 11500207 round 10, seq 1903: Sawhorn Nemesis (2/4) and Hideous
// Taskmaster (7/2) attacked the group-hug seat at 35 while Salvation
// Colossus's "whenever you attack, other creatures you control get +2/+2
// and gain indestructible" was on the stack. The attackers showed 9 (18
// with the Nemesis's doubling, damage_doubler.go) and dealt 26. The
// Colossus now declares the pump (Fires you_attack, TeamPump {2, 2,
// [indestructible]}, TeamPumpOthers), so the attack reads (4 + 9) × 2.
//
// The row is found by the stack item's label (stackRowPurpose). The pump
// reaches each attacker its controller controls, less the source when
// TeamPumpOthers and under TeamPumpMinPower, TeamPumpSubtype and
// TeamPumpExceptSubtype as the crack-back reads Goreclaw's (attackPumped).
// A self_attacks row pumps only if its source is among the attackers. A
// per-creature pump (TeamPumpPerCreature) is not read here. The attackers
// are locked in, so the set the pump will reach as it resolves (CR
// 611.2c) is the one on the view. Copies: the view is not touched.
//
// Off (BaselineConfig and `heuristic-without:ReadsStackAttackPumps`) the
// attackers are read as they stand.

// stackPumped is attacker a with the power and keywords of every
// opponent's attack-trigger team pump on the stack that reaches it; a
// itself when none does or the switch is off.
func (p *Policy) stackPumped(st *state, a *protocol.CardView) *protocol.CardView {
	if !p.cfg.ReadsStackAttackPumps || a == nil || st.view == nil {
		return a
	}
	out := a
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Kind != "triggered" || it.Controller == st.me || it.Controller != a.Controller {
			continue
		}
		src := st.bf[it.SourceCardID]
		pp := stackRowPurpose(src, it.Kind, it.Label)
		if pp == nil || pp.TeamPump == nil || pp.TeamPumpPerCreature || !stackPumpReaches(pp, src, a) {
			continue
		}
		if out == a {
			cp := *a
			cp.Abilities = append([]string(nil), a.Abilities...)
			out = &cp
		}
		out.Power += pp.TeamPump.Power
		out.Toughness += pp.TeamPump.Toughness
		out.Abilities = append(out.Abilities, pp.TeamPump.Keywords...)
	}
	return out
}

// stackPumpReaches reports whether the attack trigger pp of src pumps
// attacker a.
func stackPumpReaches(pp *protocol.PurposeView, src, a *protocol.CardView) bool {
	switch pp.Fires {
	case "you_attack":
	case "self_attacks":
		if src.AttackingTarget == "" {
			return false
		}
	default:
		return false
	}
	if pp.TeamPumpOthers && a.InstanceID == src.InstanceID {
		return false
	}
	if pp.TeamPumpMinPower > 0 && a.Power < pp.TeamPumpMinPower {
		return false
	}
	if pp.TeamPumpSubtype != "" && !hasSubtypeWord(a, strings.ToLower(pp.TeamPumpSubtype)) {
		return false
	}
	if pp.TeamPumpExceptSubtype != "" && hasSubtypeWord(a, strings.ToLower(pp.TeamPumpExceptSubtype)) {
		return false
	}
	return true
}
