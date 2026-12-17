package game

// LOCAL AUDIT HOOK — not for commit. Records every auto-tapped cast and
// every refused affordability probe, with an exhaustive check of the
// planner's own candidate set, to $CMDCTRL_AUTOTAP_AUDIT (JSONL).

import (
	"encoding/json"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

var (
	auditMu   sync.Mutex
	auditFile *os.File
	auditSeen = map[string]bool{}
)

func init() {
	if p := os.Getenv("CMDCTRL_AUTOTAP_AUDIT"); p != "" {
		f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err == nil {
			auditFile = f
		}
	}
}

func auditOn() bool { return auditFile != nil }

func auditWrite(rec map[string]any) {
	b, _ := json.Marshal(rec)
	auditMu.Lock()
	auditFile.Write(append(b, '\n'))
	auditMu.Unlock()
}

// ---- exhaustive payability over a candidate set ----

type exSlot struct {
	opts  []string
	kinds ManaSourceKinds
}

// exPayable reports whether some choice of one candidate per card (and
// any subset of the costed candidates) pays cost. With too many
// combinations, a card's alternatives are merged slot by slot (an
// over-approximation) and approx is true.
func exPayable(cost ParsedCost, x int, ordinary, costed []tapSource, keep func(tapSource) bool) (bool, bool) {
	cost = cost.unfolded()
	byCard := map[uuid.UUID][]tapSource{}
	var order []uuid.UUID
	for _, s := range ordinary {
		if keep != nil && !keep(s) {
			continue
		}
		if _, ok := byCard[s.CardID]; !ok {
			order = append(order, s.CardID)
		}
		byCard[s.CardID] = append(byCard[s.CardID], s)
	}
	var cst []tapSource
	for _, s := range costed {
		if keep != nil && !keep(s) {
			continue
		}
		if _, dup := byCard[s.CardID]; dup {
			byCard[s.CardID] = append(byCard[s.CardID], s)
			continue
		}
		cst = append(cst, s)
	}
	if len(cst) > 5 {
		cst = cst[:5]
	}
	approx := false
	combos := 1
	for _, id := range order {
		combos *= len(byCard[id])
		if combos > 2048 {
			approx = true
			break
		}
	}
	if approx {
		for _, id := range order {
			byCard[id] = []tapSource{mergeAlternatives(byCard[id])}
		}
	}
	pick := make([]int, len(order))
	for {
		for mask := 0; mask < 1<<len(cst); mask++ {
			var chosen []tapSource
			for i, id := range order {
				chosen = append(chosen, byCard[id][pick[i]])
			}
			for k := range cst {
				if mask&(1<<k) != 0 {
					chosen = append(chosen, cst[k])
				}
			}
			if exPays(cost, x, chosen) {
				return true, approx
			}
		}
		i := 0
		for ; i < len(order); i++ {
			pick[i]++
			if pick[i] < len(byCard[order[i]]) {
				break
			}
			pick[i] = 0
		}
		if i == len(order) {
			return false, approx
		}
	}
}

// mergeAlternatives folds one card's alternative candidates into one: the
// most slots any of them has, each slot offering every colour any
// candidate offers there, and no mana cost (costed alternatives are
// dropped when an ordinary one exists).
func mergeAlternatives(alts []tapSource) tapSource {
	var ord []tapSource
	for _, a := range alts {
		if a.Cost.requiredCount() == 0 && a.Cost.GenericWithX(0) == 0 {
			ord = append(ord, a)
		}
	}
	if len(ord) == 0 {
		return alts[0]
	}
	out := ord[0]
	n := 0
	for _, a := range ord {
		n = max(n, len(a.Slots))
	}
	slots := make([]ProducedManaEntry, n)
	for _, a := range ord {
		for k, sl := range a.Slots {
			for _, o := range sl.Options {
				if !colorOffered(slots[k].Options, o) {
					slots[k].Options = append(slots[k].Options, o)
				}
			}
		}
	}
	out.Slots = slots
	out.TriggerSlots = 0
	return out
}

type exReq struct {
	r     ColorRequirement
	owner int // -1 for the cost itself; else a costed source's index, which cannot pay its own cost
}

func exPays(cost ParsedCost, x int, chosen []tapSource) bool {
	type ownedSlot struct {
		exSlot
		owner int
	}
	var slots []ownedSlot
	var reqs []exReq
	for _, r := range cost.Required {
		reqs = append(reqs, exReq{r: r, owner: -1})
	}
	generic := cost.GenericWithX(x)
	ownGenericNeed := map[int]int{}
	ownSlots := map[int]int{}
	for i, s := range chosen {
		for k, sl := range s.Slots {
			n := 1
			for _, a := range sl.Amounts {
				if a > n {
					n = a
				}
			}
			if sl.Distinct > n {
				n = sl.Distinct
			}
			for j := 0; j < n; j++ {
				slots = append(slots, ownedSlot{exSlot{opts: sl.Options, kinds: s.slotKinds(k)}, i})
				ownSlots[i]++
			}
		}
		if s.Cost.requiredCount() > 0 || s.Cost.GenericWithX(0) > 0 {
			c := s.Cost.unfolded()
			for _, r := range c.Required {
				reqs = append(reqs, exReq{r: r, owner: i})
			}
			generic += c.GenericWithX(0)
			ownGenericNeed[i] = c.GenericWithX(0) + len(c.Required)
		}
	}
	// a costed source's cost must come from other sources' mana
	for i, need := range ownGenericNeed {
		if len(slots)-ownSlots[i] < need {
			return false
		}
	}
	match := make([]int, len(slots))
	for i := range match {
		match[i] = -1
	}
	pays := func(r exReq, s ownedSlot) bool {
		if r.owner >= 0 && r.owner == s.owner {
			return false
		}
		for _, o := range s.opts {
			if r.r.PaidBy(o, s.kinds) {
				return true
			}
		}
		return false
	}
	var try func(r int, seen []bool) bool
	try = func(r int, seen []bool) bool {
		for j := range slots {
			if seen[j] || !pays(reqs[r], slots[j]) {
				continue
			}
			seen[j] = true
			if match[j] < 0 || try(match[j], seen) {
				match[j] = r
				return true
			}
		}
		return false
	}
	matched := 0
	for r := range reqs {
		if try(r, make([]bool, len(slots))) {
			matched++
		} else if reqs[r].r.HasNumericAlt {
			generic += reqs[r].r.NumericAlt
		} else {
			return false
		}
	}
	return len(slots)-matched >= generic
}

func costly(s tapSource) bool {
	return s.Sacrifices || s.Pain > 0 || s.Energy > 0 || s.LeavesHand || s.FreeOncePerTurn || s.Table
}

// ---- hooks ----

type auditCtx struct {
	ordinary, costed []tapSource
}

func (g *Game) auditGather(controller uuid.UUID, ctx ManaSpendContext, excluded map[uuid.UUID]bool) auditCtx {
	excluded = g.excludeNonQualifyingSourcesLocked(controller, excluded, ctx.SourceOnly)
	ctx = ctx.narrowedBy(ParsedCost{})
	wish := g.autoTapWishFor(controller, ctx, 0)
	ord := gatherWishedSources(g, controller, excluded, wish)
	var cst []tapSource
	if !g.producesManaReplacementsExistLocked() {
		cst = netPositiveCosted(gatherSources(g, controller, excluded, wish.withoutRestricted(), true))
	}
	return auditCtx{ordinary: ord, costed: cst}
}

func (g *Game) auditCardName(id uuid.UUID) string {
	if id == uuid.Nil {
		return ""
	}
	return g.cardNameLocked(id)
}

func describeSources(g *Game, ss []tapSource) []string {
	var out []string
	for _, s := range ss {
		var sl []string
		for _, x := range s.Slots {
			sl = append(sl, strings.Join(x.Options, "/"))
		}
		tag := ""
		if s.Keep == keepUtility {
			tag += "U"
		}
		if s.Keep == keepManaCreature {
			tag += "C"
		}
		if costly(s) {
			tag += "$"
		}
		if s.Cost.requiredCount() > 0 || s.Cost.GenericWithX(0) > 0 {
			tag += "cost=" + s.Cost.String()
		}
		out = append(out, g.auditCardName(s.CardID)+"["+strings.Join(sl, ",")+"]"+tag)
	}
	return out
}

// auditProbe is called when the enumerator's affordability probe says no.
func (g *Game) auditProbe(controller uuid.UUID, cost ParsedCost, x int, ctx ManaSpendContext, excluded map[uuid.UUID]bool, dur time.Duration) {
	p := g.playerByIDLocked(controller)
	if p == nil || p.ManaPool.Total() > 0 || ctx.NoMana {
		return
	}
	ac := g.auditGather(controller, ctx, excluded)
	ok, unknown := exPayable(cost, x, ac.ordinary, ac.costed, nil)
	if !ok && !unknown {
		return
	}
	key := g.ID.String() + "|" + auditItoa(g.Turn.Round) + "|" + cost.String() + "|" + g.auditCardName(ctx.spellCard)
	auditMu.Lock()
	seen := auditSeen[key]
	auditSeen[key] = true
	auditMu.Unlock()
	if seen {
		return
	}
	auditWrite(map[string]any{"kind": "probe_refused", "game": g.ID.String(), "turn": g.Turn.Round,
		"card": g.auditCardName(ctx.spellCard), "cost": cost.String(), "x": x, "unknown": unknown,
		"sources": describeSources(g, ac.ordinary), "costed": describeSources(g, ac.costed), "ns": dur.Nanoseconds()})
}

func auditItoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

// auditCast is called from applyAutoTapLocked after the plan is made.
func (g *Game) auditCast(p *Player, card Card, cost ParsedCost, x int, ctx ManaSpendContext, excluded map[uuid.UUID]bool, plan tapPlan, ok bool, dur time.Duration) {
	ac := g.auditGather(p.ID, ctx, excluded)
	rec := map[string]any{"kind": "cast", "game": g.ID.String(), "turn": g.Turn.Round, "card": card.Name,
		"cost": cost.String(), "x": x, "ok": ok, "ns": dur.Nanoseconds(),
		"nsources": len(ac.ordinary) + len(ac.costed), "pool": p.ManaPool.Total() > 0}
	if p.ManaPool.Total() > 0 {
		auditWrite(rec)
		return
	}
	if !ok {
		ex, unknown := exPayable(cost, x, ac.ordinary, ac.costed, nil)
		rec["ex_payable"] = ex
		rec["unknown"] = unknown
		rec["sources"] = describeSources(g, ac.ordinary)
		rec["costed"] = describeSources(g, ac.costed)
		auditWrite(rec)
		return
	}
	inPlan := map[uuid.UUID]bool{}
	for _, e := range plan {
		inPlan[e.CardID] = true
	}
	var planSrc []tapSource
	all := append(append([]tapSource(nil), ac.ordinary...), ac.costed...)
	for _, e := range plan {
		for _, s := range all {
			if s.CardID == e.CardID && s.Ref == e.Ref {
				planSrc = append(planSrc, s)
				break
			}
		}
	}
	var usedU, usedC, usedCostly, usedConsumed bool
	for _, s := range planSrc {
		usedU = usedU || s.Keep == keepUtility
		usedC = usedC || s.Keep == keepManaCreature
		usedCostly = usedCostly || costly(s)
		usedConsumed = usedConsumed || s.Sacrifices || s.LeavesHand
	}
	noNewCostly := func(s tapSource) bool { return !costly(s) || inPlan[s.CardID] }
	rec["usedU"], rec["usedC"], rec["usedCostly"] = usedU, usedC, usedCostly
	flag := false
	rest := func(s tapSource) bool { return !inPlan[s.CardID] }
	// hand cards payable from what the plan leaves (sorcery or instant)
	var leftPayable []ParsedCost
	for _, h := range p.Hand.Cards {
		if h.InstanceID == card.InstanceID || h.IsLand() || h.ManaCost == "" || strings.Contains(h.ManaCost, "X") {
			continue
		}
		if hc, err := ParseCost(h.ManaCost); err == nil {
			if ok, _ := exPayable(hc, 0, ac.ordinary, ac.costed, rest); ok {
				leftPayable = append(leftPayable, hc.unfolded())
			}
		}
	}
	// justified: some hand card the plan leaves payable could not be paid
	// alongside the cast without the excluded kind.
	justified := func(keep func(tapSource) bool) bool {
		for _, hu := range leftPayable {
			joint := cost.unfolded()
			joint.Required = append(append([]ColorRequirement(nil), joint.Required...), hu.Required...)
			joint.Generic += hu.GenericWithX(0)
			if ok, _ := exPayable(joint, x, ac.ordinary, ac.costed, keep); !ok {
				return true
			}
		}
		return false
	}
	if usedU {
		k := func(s tapSource) bool { return s.Keep != keepUtility && noNewCostly(s) }
		a, _ := exPayable(cost, x, ac.ordinary, ac.costed, k)
		rec["avoidU"] = a
		if a && !justified(k) {
			rec["avoidUunjust"] = true
			flag = true
		}
	}
	if usedC {
		k := func(s tapSource) bool { return s.Keep != keepManaCreature && noNewCostly(s) }
		a, _ := exPayable(cost, x, ac.ordinary, ac.costed, k)
		rec["avoidC"] = a
		if a && !justified(k) {
			rec["avoidCunjust"] = true
			flag = true
		}
	}
	if usedU || usedC {
		a, _ := exPayable(cost, x, ac.ordinary, ac.costed, func(s tapSource) bool { return s.Keep == keepPlain && noNewCostly(s) })
		rec["avoidUC"] = a
	}
	if usedCostly {
		k := func(s tapSource) bool { return !costly(s) }
		a, _ := exPayable(cost, x, ac.ordinary, ac.costed, k)
		rec["avoidCostly"] = a
		if a && !justified(k) {
			rec["avoidCostlyUnjust"] = true
		}
		flag = flag || a
		if a && usedConsumed {
			// next-turn: a consumed source made a colour the hand needs
			demand := handColorDemand(g, p.ID, card.InstanceID)
			for _, s := range planSrc {
				if !(s.Sacrifices || s.LeavesHand) {
					continue
				}
				for _, k := range sourceColorIdx(s) {
					if demand["WUBRG"[k:k+1]] > 0 {
						rec["consumedNeededColour"] = true
					}
				}
			}
		}
	}
	// stranded this turn: another hand card jointly payable with the
	// cast before, but not payable from what the plan leaves.
	var stranded, strandedInstant []string
	planSlots := 0
	for _, s := range planSrc {
		planSlots += len(s.Slots)
		planSlots -= s.Cost.GenericWithX(0) + s.Cost.requiredCount()
	}
	cu := cost.unfolded()
	excess := planSlots > cu.GenericWithX(x)+len(cu.Required)
	rec["excess"] = excess
	for _, h := range p.Hand.Cards {
		if excess {
			break
		}
		if h.InstanceID == card.InstanceID || h.IsLand() || h.ManaCost == "" {
			continue
		}
		hc, err := ParseCost(h.ManaCost)
		if err != nil || strings.Contains(h.ManaCost, "X") {
			continue
		}
		if ok, _ := exPayable(hc, 0, ac.ordinary, ac.costed, nil); !ok {
			continue
		}
		if ok, _ := exPayable(hc, 0, ac.ordinary, ac.costed, rest); ok {
			continue
		}
		joint := cost.unfolded()
		hu := hc.unfolded()
		joint.Required = append(append([]ColorRequirement(nil), joint.Required...), hu.Required...)
		joint.Generic += hu.GenericWithX(0)
		if ok, _ := exPayable(joint, x, ac.ordinary, ac.costed, noNewCostly); !ok {
			continue
		}
		stranded = append(stranded, h.Name)
		instant := h.IsInstant()
		for _, k := range h.Keywords {
			instant = instant || strings.EqualFold(k, "flash")
		}
		if instant {
			strandedInstant = append(strandedInstant, h.Name)
		}
	}
	if len(stranded) > 0 {
		rec["stranded"] = stranded
		flag = true
	}
	if len(strandedInstant) > 0 {
		rec["strandedInstant"] = strandedInstant
	}
	if flag || dur > 20*time.Millisecond {
		rec["sources"] = describeSources(g, ac.ordinary)
		rec["costed"] = describeSources(g, ac.costed)
		rec["plan"] = describeSources(g, planSrc)
		var hand []string
		for _, h := range p.Hand.Cards {
			hand = append(hand, h.Name+" "+h.ManaCost)
		}
		sort.Strings(hand)
		rec["hand"] = hand
	}
	auditWrite(rec)
}

func (g *Game) auditProbeTimed(controller uuid.UUID, cost ParsedCost, x int, ctx ManaSpendContext, excluded map[uuid.UUID]bool, d time.Duration, ok bool) {
	if !ok {
		g.auditProbe(controller, cost, x, ctx, excluded, d)
	}
	if d > 20*time.Millisecond {
		ac := g.auditGather(controller, ctx, excluded)
		auditWrite(map[string]any{"kind": "slow_probe", "ok": ok, "game": g.ID.String(), "turn": g.Turn.Round,
			"cost": cost.String(), "x": x, "ns": d.Nanoseconds(), "nsources": len(ac.ordinary) + len(ac.costed),
			"sources": describeSources(g, ac.ordinary)})
	}
}
