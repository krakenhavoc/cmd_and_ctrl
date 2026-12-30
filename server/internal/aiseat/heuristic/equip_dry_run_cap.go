package heuristic

import (
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// equip_dry_run_cap.go — #9944: a cap on one decision's equip dry runs.
//
// Two rules price an equip by a whole dry run of the attack planner on the
// board after the move: a haste Equipment moved onto a summoning-sick
// creature (haste_equip_move.go, #7207) and an Equipment moved for a kill
// (equip_split.go, #7150). Each move to another creature is one more dry
// run, and a dry run declares up to dryRunMaxAttackers attackers, asking
// the planner afresh before each. haste_share.go already shares every run
// with the same board between Rank and decide, so every run left is a
// different board. On curated table 2 (seed 15702006, data157)
// mono-green-stompy's Swiftfoot Boots beside a dozen creatures made twelve
// dry runs of sixteen declarations each, and one main-phase window took
// 3.3 s on an idle core and 3.5–4.1 s under load, past the 2 s think limit.
//
// With Config.CapEquipDryRuns a decision makes a bounded number of those
// runs on a moved board. The board as it stands is run once anyway
// (hasteBase), and its run's declarations, the attackers it sends and the
// pass that ends it, are what one run costs here: the decision may make as
// many moved runs as fit in equipDryRunSteps declarations at that cost,
// never fewer than equipDryRunMin and never more than equipDryRunMax. A
// small board's runs are cheap, and the window keeps every one. When the
// window's moves ask for more runs than that, the runs go to the moves whose
// new host hits hardest (combat power, then the moves' own order), and each
// other move is judged as the rule judges a move it has no dry run for: a
// haste move is not proven (no gain, the Equipment stays), and a split is
// left to the other equip rules, as when no kill is in reach. The cap is a
// count, not a clock, so a lockstep replay is the same game on any machine.

const (
	// equipDryRunSteps is the declarations one decision's moved runs may
	// cost, at the base run's count each: three runs of dryRunMaxAttackers.
	equipDryRunSteps = 3 * dryRunMaxAttackers
	// equipDryRunMin and equipDryRunMax bound the moved runs a decision
	// may make, whatever the base run costs.
	equipDryRunMin = 3
	equipDryRunMax = 8
)

// equipRunCap is one state's choice of the equip moves it dry-runs. A nil
// allowed is every move.
type equipRunCap struct {
	allowed map[string]bool
}

// equipRunAllowed reports whether the equip of src onto target may have its
// dry run in this decision.
func (p *Policy) equipRunAllowed(st *state, src, target *protocol.CardView) bool {
	if !p.cfg.CapEquipDryRuns || src == nil || target == nil {
		return true
	}
	if st.equipRuns == nil {
		st.equipRuns = p.pickEquipRuns(st)
	}
	return st.equipRuns.allowed == nil || st.equipRuns.allowed[splitKey(src, target)]
}

// pickEquipRuns is st's choice: every equip move of the window that one of
// the two rules would dry-run, and the ones of them it keeps.
func (p *Policy) pickEquipRuns(st *state) *equipRunCap {
	type want struct {
		key   string
		power int
	}
	var wants []want
	seen := map[string]bool{}
	for _, m := range st.landChoices {
		if m.Kind != legal.KindActivate {
			continue
		}
		cp := decode[activateParams](m.Params)
		src := st.bf[cp.SourceCardID]
		if src == nil {
			continue
		}
		target := p.equipRunTarget(st, src, cp)
		if target == nil {
			continue
		}
		key := splitKey(src, target)
		if seen[key] {
			continue
		}
		seen[key] = true
		wants = append(wants, want{key: key, power: combatPower(target)})
	}
	if len(wants) <= equipDryRunMin {
		return &equipRunCap{}
	}
	// Every move that wants a run reads the base run first, so asking for it
	// here changes nothing but when it is made.
	n := min(max(equipDryRunSteps/(len(p.hasteBase(st))+1), equipDryRunMin), equipDryRunMax)
	if len(wants) <= n {
		return &equipRunCap{}
	}
	sort.SliceStable(wants, func(i, j int) bool { return wants[i].power > wants[j].power })
	out := &equipRunCap{allowed: make(map[string]bool, n)}
	for _, w := range wants[:n] {
		out.allowed[w.key] = true
	}
	return out
}

// equipRunTarget is the equip's target when hasteMoveByPlan or
// judgeEquipSplit would dry-run the board after it, nil otherwise. The two
// never both want one move: the haste move's target is summoning sick, and
// a split's is not.
func (p *Policy) equipRunTarget(st *state, src *protocol.CardView, cp activateParams) *protocol.CardView {
	if _, target, _, run := p.hasteMoveRun(st, src, cp); run {
		return target
	}
	host, target := p.splitPair(st, src, cp)
	if host == nil {
		return nil
	}
	if h := p.splitMoves; h != nil && h.seat == st.me && h.turn == st.turn && h.ids[src.InstanceID] {
		return nil
	}
	if _, ok := p.splitInReach(st, src, host, target); !ok {
		return nil
	}
	return target
}
