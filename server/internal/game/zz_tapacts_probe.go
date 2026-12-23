package game

// zz_tapacts_probe.go — tapacts1's payment-level auto-tap audit probe.
// NEVER MERGE. It hooks every payer that carries out an auto-tap plan
// (casts with and without X, activated abilities including equip and
// mana sinks, mana abilities with a mana cost, pay-unless costs) and,
// on clones, compares the plan with the plans reachable by leaving out
// up to three of the sources it used, on tapaudit8's axes.

import (
	"encoding/json"
	"fmt"
	"reflect"
	"os"
	"sort"
	"strings"
	"sync"

	"github.com/google/uuid"
)

var actsTapsSelf = true

var (
	actsMu    sync.Mutex
	actsOut   *os.File
	actsBusy  bool
	actsGame  uuid.UUID
	actsSeq   = -1
	actsExtra map[uuid.UUID]bool
)

func init() {
	if p := os.Getenv("TAPACTS_OUT"); p != "" {
		if f, err := os.Create(p); err == nil {
			actsOut = f
		}
	}
}

type actsMetrics struct {
	Life, Sacs, Cards, Energy, Keep, Left int
	Held                                  uint64
	Used                                  []string
	usedIDs                               []uuid.UUID
	Pool                                  int
	Colours                               int
	Creat, Frozen, Sick, Ready, Power     int
	SickNames                             []string
}

type actsRecord struct {
	Seq    int         `json:"seq"`
	Game   string      `json:"game"`
	Turn   int         `json:"turn"`
	Kind   string      `json:"kind"`
	Inst   bool        `json:"inst"`
	Step   string      `json:"step"`
	Card   string      `json:"card"`
	Cost   string      `json:"cost"`
	X      int         `json:"x"`
	Chosen actsMetrics `json:"chosen"`
	Better actsMetrics `json:"better"`
	Locks  []string    `json:"locks"`
	Board  []string    `json:"board"`
	Hand   []string    `json:"hand"`
	Pool0  int         `json:"pool0"`
	Restored []string  `json:"restored"`
	Soft     bool      `json:"soft"`
	Axis     string    `json:"axis"`
}

// auditPaymentHook is called by a payer once autoTapFundedLocked has
// returned a plan and before it is carried out. Caller holds g.mu.
func auditPaymentHook(g *Game, p *Player, locked bool, kind string, paidID uuid.UUID, cost ParsedCost, x int, ctx ManaSpendContext, excluded map[uuid.UUID]bool, prefer ManaSourceKinds) {
	if actsOut == nil || p == nil {
		return
	}
	actsMu.Lock()
	if actsBusy {
		actsMu.Unlock()
		return
	}
	actsBusy = true
	actsMu.Unlock()
	defer func() {
		actsMu.Lock()
		actsBusy = false
		actsMu.Unlock()
	}()
	if g.ID != actsGame {
		actsGame = g.ID
		actsSeq++
	}
	if locked {
		actsOut.WriteString("{\"l\":1,\"seq\":" + itoaActs(actsSeq) + "}\n")
		return
	}
	if x > 0 && kind == "cast" {
		kind = "castX"
	}
	if x > 0 && strings.HasPrefix(kind, "act:") {
		kind = "actX:" + kind[4:]
	}
	inst := len(g.Stack.Cards) > 0 || g.activePlayerIDLocked() != p.ID ||
		(g.Turn.Step != StepPrecombatMain && g.Turn.Step != StepPostcombatMain && g.Turn.Step != "")
	pre := g.cloneLocked()
	run := func(locks []uuid.UUID, chosen *actsMetrics) (actsMetrics, bool) {
		c := pre.cloneLocked()
		cp := c.playerByIDLocked(p.ID)
		ex := map[uuid.UUID]bool{}
		for k, v := range excluded {
			ex[k] = v
		}
		for _, id := range locks {
			ex[id] = true
		}
		plan, short, ok := c.autoTapFundedLocked(cp, cost, x, ctx, ex, prefer)
		if !ok {
			return actsMetrics{}, false
		}
		c.materializePlanInLocked(cp, plan, short, ctx)
		if _, ok := cp.ManaPool.SpendManaFor(cost, x, ctx); !ok {
			return actsMetrics{}, false
		}
		skip := uuid.Nil
		if strings.HasPrefix(kind, "cast") {
			skip = paidID
		}
		m := actsMeasure(pre, c, p.ID, skip)
		// The source's own {T} is not paid on the clone: when the payer
		// left the source out (its cost taps or spends it), count it as
		// spent so no plan is judged to leave it for a held card.
		// Every permanent the cost's other components spend (its
		// sacrifices, taps, exiles) is spent too: the payer excluded it.
		for i := range c.Battlefield.Cards {
			if excluded[c.Battlefield.Cards[i].InstanceID] {
				c.Battlefield.Cards[i].Tapped = true
			}
		}
		if chosen == nil || (m.Life <= chosen.Life && m.Sacs <= chosen.Sacs && m.Cards <= chosen.Cards && m.Energy <= chosen.Energy && m.Keep <= chosen.Keep) {
			actsFill(c, p.ID, paidID, &m)
		} else {
			m.Left = -1
		}
		return m, true
	}
	chosen, ok := run(nil, nil)
	if !ok {
		actsOut.WriteString("{\"f\":1,\"kind\":\"" + kind + "\"}\n")
		return
	}
	hdr, _ := json.Marshal(map[string]any{"a": 1, "seq": actsSeq, "kind": kind, "inst": inst, "n": len(chosen.usedIDs)})
	actsOut.Write(append(hdr, '\n'))
	if len(chosen.usedIDs) == 0 {
		return
	}
	seen := map[string]bool{}
	key := func(ids []uuid.UUID) string {
		s := make([]string, len(ids))
		for i, id := range ids {
			s[i] = id.String()
		}
		sort.Strings(s)
		return strings.Join(s, ",")
	}
	var queue [][]uuid.UUID
	push := func(base, used []uuid.UUID) {
		if len(base) >= 3 {
			return
		}
		for _, id := range used {
			n := append(append([]uuid.UUID(nil), base...), id)
			if k := key(n); !seen[k] {
				seen[k] = true
				queue = append(queue, n)
			}
		}
	}
	push(nil, chosen.usedIDs)
	var best *actsMetrics
	var bestLocks []uuid.UUID
	var softs []actsMetrics
	var altsAll []actsMetrics
	for d := 0; len(queue) > 0 && d < 48; d++ {
		n := queue[0]
		queue = queue[1:]
		m, ok := run(n, &chosen)
		if !ok {
			continue
		}
		if m.Left >= 0 && m.Life == chosen.Life && m.Sacs == chosen.Sacs && m.Cards == chosen.Cards && m.Energy == chosen.Energy && m.Keep == chosen.Keep && m.Left == chosen.Left && m.Held == chosen.Held {
			softs = append(softs, m)
		}
		altsAll = append(altsAll, m)
		if actsDominates(m, chosen) && (best == nil || actsDominates(m, *best)) {
			mm := m
			best, bestLocks = &mm, n
		}
		push(n, m.usedIDs)
	}
	soft := false
	if best == nil {
		for _, m := range softs {
			if m.Colours&chosen.Colours == chosen.Colours && m.Colours != chosen.Colours {
				mm := m
				best, soft = &mm, true
				break
			}
		}
	}
	axis := ""
	if best == nil {
		// tap23 axes: a creature or a frozen rock spent where a plan
		// as good on every other axis spends fewer.
		var abest *actsMetrics
		for _, m := range altsAll {
			if m.Left < 0 || m.Life > chosen.Life || m.Sacs > chosen.Sacs || m.Cards > chosen.Cards || m.Energy > chosen.Energy || m.Left < chosen.Left || m.Held&chosen.Held != chosen.Held {
				continue
			}
			if m.Colours&chosen.Colours != chosen.Colours {
				continue
			}
			if m.Creat < chosen.Creat && m.Frozen <= chosen.Frozen && len(m.usedIDs) <= len(chosen.usedIDs)+1 {
				mm := m
				abest, axis = &mm, "creature"
				break
			}
			if m.Creat == chosen.Creat && m.Frozen <= chosen.Frozen && m.Keep <= chosen.Keep && m.Power < chosen.Power && len(m.usedIDs) <= len(chosen.usedIDs) {
				mm := m
				abest, axis = &mm, "power"
				break
			}
			if m.Frozen < chosen.Frozen && m.Creat <= chosen.Creat && len(m.usedIDs) <= len(chosen.usedIDs)+1 {
				mm := m
				abest, axis = &mm, "frozen"
				break
			}
		}
		best = abest
		if best == nil && chosen.Sick > 0 {
			best, axis = &chosen, "sick"
		}
	}
	if best == nil {
		return
	}
	name := g.cardNameLocked(paidID)
	rec := actsRecord{Seq: actsSeq, Game: g.ID.String(), Turn: g.Turn.Round, Kind: kind, Inst: inst, Step: string(g.Turn.Step),
		Card: name, Cost: cost.String(), X: x, Chosen: chosen, Better: *best, Pool0: p.ManaPool.Total(), Soft: soft, Axis: axis}
	for _, id := range bestLocks {
		rec.Locks = append(rec.Locks, g.cardNameLocked(id))
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != p.ID {
			continue
		}
		s := c.Name
		if c.Tapped {
			s += " (T)"
		}
		rec.Board = append(rec.Board, s)
	}
	for _, c := range p.Hand.Cards {
		rec.Hand = append(rec.Hand, c.Name+" "+c.ManaCost)
	}
	for _, c := range p.Command.Cards {
		rec.Hand = append(rec.Hand, "[cmd] "+c.Name+" "+c.ManaCost)
	}
	if os.Getenv("TAPACTS_RESTORE") != "" && strings.HasPrefix(kind, "cast") {
		if card := g.findCardByIDLocked(paidID); card != nil {
			params := CastSpellParams{AutoTap: true, XValue: x}
			ctx2 := g.WithSpellNumberForEffect(ManaSpendForCastParams(*card, params).PaidBy(p.ID))
			ex2 := g.castAutoTapExclusionsLocked(p.ID, *card, params)
			c2, _ := ParseCost(cost.String())
			rec.Restored = append(rec.Restored, fmt.Sprintf("ctxEq=%v exEq=%v costEq=%v prefer=%v/%v ctx=%+v ctx2=%+v cost=%+v ex=%v", reflect.DeepEqual(ctx, ctx2), reflect.DeepEqual(excluded, ex2), reflect.DeepEqual(c2, cost), prefer, WantedManaSourcesFor(*card), ctx, ctx2, cost, excluded))
		}
	}
	if os.Getenv("TAPACTS_RESTORE") != "" {
		if g2, err := g.cloneLocked().CaptureSnapshot().Restore(); err == nil {
			pre = g2
			if m, ok := run(nil, nil); ok {
				rec.Restored = append(rec.Restored, m.Used...)
			}
		}
	}
	b, _ := json.Marshal(rec)
	actsOut.Write(append(b, '\n'))
	if dir := os.Getenv("TAPACTS_SNAPS"); dir != "" {
		snap := g.cloneLocked().CaptureSnapshot()
		sb, err := json.Marshal(map[string]any{"snapshot": snap, "player": p.ID, "paid": paidID, "cost": cost.String(), "x": x, "record": rec})
		if err == nil {
			os.WriteFile(dir+"/"+g.ID.String()[:8]+"-r"+itoaActs(rec.Turn)+"-"+kind+"-"+strings.ReplaceAll(name, " ", "_")+".json", sb, 0o644)
		}
	}
}

func actsDominates(a, b actsMetrics) bool {
	if a.Life > b.Life || a.Sacs > b.Sacs || a.Cards > b.Cards || a.Energy > b.Energy || a.Keep > b.Keep || a.Left < b.Left {
		return false
	}
	if a.Held&b.Held != b.Held {
		return false
	}
	return a.Life < b.Life || a.Sacs < b.Sacs || a.Cards < b.Cards || a.Energy < b.Energy || a.Keep < b.Keep || a.Left > b.Left || a.Held != b.Held
}

func actsMeasure(pre, c *Game, playerID, paidID uuid.UUID) actsMetrics {
	var m actsMetrics
	pp := pre.playerByIDLocked(playerID)
	cp := c.playerByIDLocked(playerID)
	m.Life = pp.Life - cp.Life
	m.Energy = pp.Energy - cp.Energy
	m.Cards = pp.Hand.Size() - cp.Hand.Size()
	if m.Cards < 0 {
		m.Cards = 0
	}
	after := map[uuid.UUID]*Card{}
	for i := range c.Battlefield.Cards {
		after[c.Battlefield.Cards[i].InstanceID] = &c.Battlefield.Cards[i]
	}
	for i := range pre.Battlefield.Cards {
		b := &pre.Battlefield.Cards[i]
		if b.Controller != playerID || b.InstanceID == paidID {
			continue
		}
		a := after[b.InstanceID]
		switch {
		case a == nil:
			m.Sacs++
			m.Used = append(m.Used, b.Name+" (sac)")
			m.usedIDs = append(m.usedIDs, b.InstanceID)
		case !b.Tapped && a.Tapped:
			m.Used = append(m.Used, b.Name)
			m.usedIDs = append(m.usedIDs, b.InstanceID)
			if autoTapKeepRank(b) != keepPlain {
				m.Keep++
			}
			if b.IsCreature() {
				m.Creat++
				if pre.ActivationSummoningSickLocked(b, playerID) {
					m.Sick++
					m.SickNames = append(m.SickNames, b.Name)
				} else if actsCouldFight(pre, b, playerID) {
					m.Ready++
					if pw := b.CurrentPower(); pw > 0 {
						m.Power += pw
					}
				}
			}
			if sourceFrozenLocked(pre, *b, pre.activeUntapStepRestrictionsLocked(), playerID) {
				m.Frozen++
			}
			if b.Name == "City of Brass" {
				m.Life++
			}
		}
	}
	sort.Strings(m.Used)
	m.Pool = cp.ManaPool.Total()
	return m
}

func actsFill(c *Game, playerID, paidID uuid.UUID, m *actsMetrics) {
	cp := c.playerByIDLocked(playerID)
	all := func(tapSource) bool { return true }
	pays := func(n int) bool {
		if _, ok := c.autoTapWishedLocked(playerID, ParsedCost{Generic: n}, 0, nil, &autoTapWish{}); ok {
			return true
		}
		_, ok := c.autoTapCostedPooledLocked(cp, nil, ParsedCost{Generic: n}, 0, nil, &autoTapWish{}, all)
		return ok
	}
	lo, hi := 0, 41
	for hi-lo > 1 {
		mid := (lo + hi) / 2
		if pays(mid) {
			lo = mid
		} else {
			hi = mid
		}
	}
	m.Left = lo
	for i, col := range []string{"{W}", "{U}", "{B}", "{R}", "{G}"} {
		pc, _ := ParseCost(col)
		if _, ok := c.autoTapWishedLocked(playerID, pc, 0, nil, &autoTapWish{}); ok {
			m.Colours |= 1 << uint(i)
		}
	}
	j := &heldJudge{g: c, controller: playerID, held: heldCardsFor(c, playerID, paidID), lands: landDropColors(c, playerID), base: map[uuid.UUID]bool{}}
	j.sources = heldSourceMemo(c, nil)
	for i, h := range j.held {
		if i >= 64 {
			break
		}
		j.solves = 0
		if j.payable(h, map[uuid.UUID]bool{}) {
			m.Held |= 1 << uint(i)
		}
	}
}

// actsCouldFight: an untapped, unsick creature with power on its
// controller's turn before attackers are declared, or on another's turn
// before blockers are.
func actsCouldFight(g *Game, c *Card, playerID uuid.UUID) bool {
	if c.CurrentPower() <= 0 && g.activePlayerIDLocked() == playerID {
		return false
	}
	switch g.Turn.Step {
	case StepUntap, StepUpkeep, StepDraw, StepPrecombatMain, StepBeginCombat, "":
		return true
	case StepDeclareAttackers:
		return g.activePlayerIDLocked() != playerID
	}
	return false
}

func itoaActs(n int) string { b, _ := json.Marshal(n); return string(b) }

// ActsReplay replays a probe snapshot's payment; for the replay test.
func ActsReplay(raw []byte, lockNames []string) string {
	var doc struct {
		Snapshot json.RawMessage `json:"snapshot"`
		Player   uuid.UUID       `json:"player"`
		Paid     uuid.UUID       `json:"paid"`
		Cost     string          `json:"cost"`
		X        int             `json:"x"`
		Record   struct{ Kind string } `json:"record"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return err.Error()
	}
	var snap GameSnapshot
	if err := json.Unmarshal(doc.Snapshot, &snap); err != nil {
		return err.Error()
	}
	g, err := snap.Restore()
	if err != nil {
		return err.Error()
	}
	p := g.playerByIDLocked(doc.Player)
	cost, err := ParseCost(doc.Cost)
	if err != nil {
		return err.Error()
	}
	var ctx ManaSpendContext
	var prefer ManaSourceKinds
	excluded := map[uuid.UUID]bool{}
	if strings.HasPrefix(doc.Record.Kind, "cast") {
		card := g.findCardByIDLocked(doc.Paid)
		params := CastSpellParams{AutoTap: true, XValue: doc.X}
		ctx = g.WithSpellNumberForEffect(ManaSpendForCastParams(*card, params).PaidBy(p.ID))
		excluded = g.castAutoTapExclusionsLocked(p.ID, *card, params)
		prefer = WantedManaSourcesFor(*card)
	}
	if strings.HasPrefix(doc.Record.Kind, "act") {
		ctx = ManaSpendContext{Purpose: SpendPurposeActivate}
		excluded[doc.Paid] = os.Getenv("TAPACTS_SELF") != ""
	}
	for _, l := range lockNames {
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			if c.Name == l && c.Controller == p.ID && !c.Tapped && !excluded[c.InstanceID] {
				excluded[c.InstanceID] = true
				break
			}
		}
	}
	plan, short, ok := g.autoTapFundedLocked(p, cost, doc.X, ctx, excluded, prefer)
	var names []string
	for _, pt := range plan {
		names = append(names, g.cardNameLocked(pt.CardID)+"/"+pt.Ref)
	}
	return fmt.Sprintf("ok=%v short=%v plan=%v", ok, short, names)
}

func actsDebug(f string, a ...any) {
	if os.Getenv("TAPACTS_DEBUG") != "" {
		fmt.Fprintf(os.Stderr, f+"\n", a...)
	}
}

func (g *Game) actsPlanNames(plan tapPlan) []string {
	var out []string
	for _, e := range plan {
		out = append(out, g.cardNameLocked(e.CardID))
	}
	return out
}
