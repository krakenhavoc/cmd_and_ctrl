package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// plan_float.go is Config.PlanCastFloatsNext (own-pool, #10161, owner
// decision of 2026-12-30: "yes, float it"). The mana keep (keep_mana.go,
// plan_keep.go) locks a source whole, so no lock can say "tap Sol Ring now
// and keep half of it". Seed 14710203 (four-seat T2), round 3, seat 1:
// Sol Ring, Arcane Signet, Simic Growth Chamber and Command Tower, and the
// plan Runic Armasaur {1}{G}{G} → Vorel of the Hull Clade {1}{G}{U}. Only
// Command Tower and the Signet for {G}{G} and Sol Ring for the {1} keep
// Vorel castable, with Sol Ring's second {C} floating for it beside the
// Chamber's {G}{U}, and the keep reserved nothing.
//
// So the plan's first cast names its next member (Decision.FloatFor). The
// runner makes the same cast with legal.Options.FloatSpareFor naming it,
// and the engine's held-card judge weighs that card alone, counting what
// a payment leaves floating toward it (game autotap_float_for.go). An
// order only: the cast is the one chosen, and its payment still pays it.

// planFloatFor is Decision.FloatFor for decision d of plan: the next
// member's card when d casts the plan's first member, the member is a
// cast this step (not one held for the end step), and the keep's locks
// (d.KeepPrices) leave its payment to the auto-tapper; "" otherwise.
func (p *Policy) planFloatFor(in aiseat.Input, d aiseat.Decision, plan []aiseat.PlanMember) string {
	if !p.cfg.KeepManaSources || !p.cfg.PlanCastKeepsNext || !p.cfg.PlanCastFloatsNext ||
		len(plan) < 2 || plan[0].Held || plan[1].Held || len(d.KeepPrices) > 0 ||
		d.Index != plan[0].Index || d.Index < 0 || d.Index >= len(in.Moves) || in.Moves[d.Index].Kind != legal.KindCast {
		return ""
	}
	next := plan[1].Index
	if next < 0 || next >= len(in.Moves) || in.Moves[next].Kind != legal.KindCast {
		return ""
	}
	first := decode[castParams](in.Moves[d.Index].Params)
	cp := decode[castParams](in.Moves[next].Params)
	if cp.InstanceID == "" || cp.InstanceID == first.InstanceID {
		return ""
	}
	return cp.InstanceID
}
