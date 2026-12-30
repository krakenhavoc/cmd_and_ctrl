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
//
// #10267: a declaration's cost is not one number. On seed 18010002's
// superfriends board (data180, round 18) three to eight runs of a handful of
// declarations each still cost 11-26 s a decision, because every
// declaration's planner made thousands of race estimates and trample
// matchings. So the cap also counts that work, still as a count: the
// estimates a run's planner makes afresh (raceEntry's race estimates and
// unblockedMemo's answers, each once, on a meter that dryRunAttackMetered
// hangs on the crack memory of each declaration's state). One decision's
// equip runs may make equipDryRunWork of them. The base run goes first and
// stops once it is past that, and then no move has a run; otherwise the
// moved runs are counted at the base run's cost, and no more of them are
// made than fit in what it leaves. On the boards the curated tables play a
// run makes few estimates and the count binds nowhere.
//
// #10287: on seed 20702002's 105-permanent token board (perf9, round 26)
// the meter read nothing: a run there makes no race estimate and asks
// unblockedPower nothing afresh, yet each took 0.15-0.25 s, and with every
// split's moved run a decision took 0.5-1.3 s. Its time was in the block
// tests (couldBlockNow, 50,000-85,000 a run) and the lethal matchings
// (lethalCombatWith, about 1,400) of the keep-home and push pricing. Both
// now count on the meter too, a block test asked afresh as one and a
// matching as one more than its attackers times its blockers, so that
// board's base run reads 96,000-134,000 and leaves the moves no run (the
// other equip rules judge them, as past the cap). Every decision of
// --seed 20702000 --games 3 --rotate stayed the same.
//
// #10297: the wide swing (attack_wide.go) was the next unmetered work. On
// seed 21102006's 112-permanent board (perf11, jund-landfall / group-hug /
// dimir-ninjas / atraxa-superfriends, round 15) each haste-move run priced
// 150-320 wide swings over 31,000-68,000 blocker and attacker pairs, which
// the meter did not see: a run read about 38,000 and took 0.15-0.25 s, so
// the cap gave a decision three or four moved runs and a pass took 0.9 s.
// Each swing wideValueNow prices now counts one more than its attackers
// times its blockers, as an estimate does.

const (
	// equipDryRunSteps is the declarations one decision's moved runs may
	// cost, at the base run's count each: three runs of dryRunMaxAttackers.
	equipDryRunSteps = 3 * dryRunMaxAttackers
	// equipDryRunMin and equipDryRunMax bound the moved runs a decision
	// may make, whatever the base run costs.
	equipDryRunMin = 3
	equipDryRunMax = 8
	// equipDryRunWork is the estimates one decision's equip dry runs may
	// make afresh, the base run's among them (#10267): the planner's race
	// estimates and unblockedPower's answers, each counted once.
	equipDryRunWork = 150_000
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
	if len(wants) == 0 {
		return &equipRunCap{}
	}
	// Every move that wants a run reads the base run first, so asking for it
	// here changes nothing but when it is made. #10267: it is made on the
	// meter, and a base run cut by it leaves no move a run.
	work, cut := p.meteredBase(st)
	if cut {
		return &equipRunCap{allowed: map[string]bool{}}
	}
	n := len(wants)
	if n > equipDryRunMin {
		n = min(max(equipDryRunSteps/(len(p.hasteBase(st))+1), equipDryRunMin), equipDryRunMax)
	}
	if work > 0 {
		n = min(n, equipDryRunWork/work-1)
	}
	if len(wants) <= n {
		return &equipRunCap{}
	}
	sort.SliceStable(wants, func(i, j int) bool { return wants[i].power > wants[j].power })
	out := &equipRunCap{allowed: make(map[string]bool, n)}
	for _, w := range wants[:max(n, 0)] {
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
