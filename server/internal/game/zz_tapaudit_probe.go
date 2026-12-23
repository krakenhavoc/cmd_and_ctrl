package game

// zz_tapaudit_probe.go — tapaudit8's probe. NOT COMMITTED.

import (
	"encoding/json"
	"os"
	"sort"
	"strings"
	"sync"

	"github.com/google/uuid"
)

var (
	auditMu     sync.Mutex
	auditOut    *os.File
	auditBusy   bool
	auditGame   uuid.UUID
	auditSeq    = -1
	auditCasts  int
	auditSkipX  int
	auditFailed int
)

func init() {
	if p := os.Getenv("TAPAUDIT_OUT"); p != "" {
		f, err := os.Create(p)
		if err == nil {
			auditOut = f
		}
	}
}

type auditMetrics struct {
	Life, Sacs, Cards, Energy, Keep, Left int
	Snow                                  int
	Held                                  uint64
	HeldN                                 int
	Used                                  []string
	usedIDs                               []uuid.UUID
	Pool                                  int
}

type auditRecord struct {
	Seq    int          `json:"seq"`
	Game   string       `json:"game"`
	Turn   int          `json:"turn"`
	Card   string       `json:"card"`
	Cost   string       `json:"cost"`
	Casts  int          `json:"casts"`
	XV     int          `json:"xv"`
	Chosen auditMetrics `json:"chosen"`
	Better auditMetrics `json:"better"`
	Locks  []string     `json:"locks"`
	Held   []string     `json:"held"`
	Board  []string     `json:"board"`
	Hand   []string     `json:"hand"`
}

func auditCastHook(g *Game, playerID, cardID uuid.UUID, params CastSpellParams) {
	if auditOut == nil || !params.AutoTap || len(params.LockedSources) > 0 {
		return
	}
	auditMu.Lock()
	if auditBusy {
		auditMu.Unlock()
		return
	}
	auditBusy = true
	auditMu.Unlock()
	defer func() {
		auditMu.Lock()
		auditBusy = false
		auditMu.Unlock()
	}()
	pre := g.Clone()
	if pre.ID != auditGame {
		auditGame = pre.ID
		auditSeq++
	}
	var card *Card
	p := pre.playerByIDLocked(playerID)
	if p == nil {
		return
	}
	for _, z := range []*Zone{p.Hand, p.Command, p.Graveyard} {
		if z == nil {
			continue
		}
		for i := range z.Cards {
			if z.Cards[i].InstanceID == cardID {
				card = &z.Cards[i]
			}
		}
	}
	if card == nil {
		return
	}
	auditSnow = WantedManaSourcesFor(*card)&ManaSourceSnow != 0
	xTag := ""
	if strings.Contains(card.ManaCost, "X") {
		xTag = ",\"xv\":" + itoaAudit(params.XValue)
	}
	var chosenP *auditMetrics
	run := func(locks []uuid.UUID) (auditMetrics, bool) {
		c := pre.Clone()
		pp := params
		pp.LockedSources = append([]uuid.UUID(nil), locks...)
		if err := c.CastSpell(playerID, cardID, pp); err != nil {
			return auditMetrics{}, false
		}
		m := auditMeasure(pre, c, playerID, cardID)
		if dbg := os.Getenv("TAPAUDIT_DEBUG"); dbg != "" && card.Name == dbg {
			cp := c.playerByIDLocked(playerID)
			_, ok1 := c.autoTapCostedPooledLocked(cp, nil, ParsedCost{Generic: 1}, 0, nil, &autoTapWish{}, func(tapSource) bool { return true })
			_, ok2 := c.autoTapWishedLocked(playerID, ParsedCost{Generic: 1}, 0, nil, &autoTapWish{})
			println("DEBUG", card.Name, len(locks), strings.Join(m.Used, ","), "pool", cp.ManaPool.Total(), "costed1", ok1, "wished1", ok2, "repl", c.producesManaReplacementsExistLocked(), "stack", len(c.Stack.Cards), "pending", len(c.PendingChoices))
		}
		if chosenP == nil || auditScalarOK(m, *chosenP) {
			auditFill(c, playerID, cardID, &m)
		} else {
			m.Left = -1
		}
		return m, true
	}
	chosen, ok := run(nil)
	chosenP = &chosen
	if !ok {
		auditFailed++
		if dir := os.Getenv("TAPAUDIT_SNAPS"); dir != "" {
			snap := g.Clone().CaptureSnapshot()
			var board []string
			for i := range pre.Battlefield.Cards {
				c := &pre.Battlefield.Cards[i]
				if c.Controller == playerID {
					s := c.Name
					if c.Tapped {
						s += " (T)"
					}
					board = append(board, s)
				}
			}
			ec := pre.Clone()
			err := ec.CastSpell(playerID, cardID, params)
			sb, e2 := json.Marshal(map[string]any{"snapshot": snap, "player": playerID, "card": cardID, "params": params, "fail": map[string]any{"card": card.Name, "cost": card.ManaCost, "turn": pre.Turn.Round, "seq": auditSeq, "board": board, "pool": p.ManaPool.Total(), "err": errString(err)}})
			if e2 == nil {
				os.WriteFile(dir+"/FAIL-"+pre.ID.String()[:8]+"-r"+itoaAudit(pre.Turn.Round)+"-"+strings.NewReplacer(" ", "_", "/", "_").Replace(card.Name)+".json", sb, 0o644)
			}
		}
		return
	}
	auditCasts++
	auditOut.WriteString("{\"a\":1,\"seq\":" + itoaAudit(auditSeq) + xTag + "}\n")
	type node struct{ locks []uuid.UUID }
	queue := []node{}
	seen := map[string]bool{}
	key := func(ids []uuid.UUID) string {
		s := make([]string, len(ids))
		for i, id := range ids {
			s[i] = id.String()
		}
		sort.Strings(s)
		return strings.Join(s, ",")
	}
	push := func(base []uuid.UUID, used []uuid.UUID) {
		if len(base) >= 3 {
			return
		}
		for _, id := range used {
			n := append(append([]uuid.UUID(nil), base...), id)
			k := key(n)
			if seen[k] {
				continue
			}
			seen[k] = true
			queue = append(queue, node{n})
		}
	}
	push(nil, chosen.usedIDs)
	dispatches := 0
	var best *auditMetrics
	var bestLocks []uuid.UUID
	for len(queue) > 0 && dispatches < 48 {
		n := queue[0]
		queue = queue[1:]
		dispatches++
		m, ok := run(n.locks)
		if !ok {
			continue
		}
		if auditDominates(m, chosen) && (best == nil || auditDominates(m, *best)) {
			mm := m
			best = &mm
			bestLocks = n.locks
		}
		push(n.locks, m.usedIDs)
	}
	if best == nil {
		return
	}
	rec := auditRecord{Seq: auditSeq, Game: pre.ID.String(), Turn: pre.Turn.Round, Card: card.Name, Cost: card.ManaCost,
		Chosen: chosen, Better: *best, XV: params.XValue}
	byID := map[uuid.UUID]*Card{}
	for i := range pre.Battlefield.Cards {
		byID[pre.Battlefield.Cards[i].InstanceID] = &pre.Battlefield.Cards[i]
	}
	for _, id := range bestLocks {
		if c := byID[id]; c != nil {
			rec.Locks = append(rec.Locks, c.Name)
		}
	}
	for i := range pre.Battlefield.Cards {
		c := &pre.Battlefield.Cards[i]
		if c.Controller != playerID {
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
	b, _ := json.Marshal(rec)
	auditOut.Write(append(b, '\n'))
	if dir := os.Getenv("TAPAUDIT_SNAPS"); dir != "" {
		snap := g.Clone().CaptureSnapshot()
		sb, err := json.Marshal(map[string]any{"snapshot": snap, "player": playerID, "card": cardID, "params": params, "record": rec})
		if err == nil {
			os.WriteFile(dir+"/"+pre.ID.String()[:8]+"-r"+itoaAudit(rec.Turn)+"-"+strings.NewReplacer(" ", "_", "/", "_").Replace(card.Name)+".json", sb, 0o644)
		}
	}
}

// auditDominates: a no worse than b on every axis and better on one.
func auditDominates(a, b auditMetrics) bool {
	if a.Life > b.Life || a.Sacs > b.Sacs || a.Cards > b.Cards || a.Energy > b.Energy || a.Keep > b.Keep || a.Left < b.Left || a.Snow < b.Snow {
		return false
	}
	if a.Held&b.Held != b.Held {
		return false
	}
	return a.Life < b.Life || a.Sacs < b.Sacs || a.Cards < b.Cards || a.Energy < b.Energy || a.Keep < b.Keep || a.Left > b.Left || a.Snow > b.Snow || a.Held != b.Held
}

func auditMeasure(pre, c *Game, playerID, cardID uuid.UUID) auditMetrics {
	var m auditMetrics
	for k, it := range c.StackMeta {
		if it != nil && (k == cardID || it.SourceCardID == cardID) && auditSnow {
			m.Snow = it.Paid.Spent().CountFrom(ManaSourceSnow)
		}
	}
	pp := pre.playerByIDLocked(playerID)
	cp := c.playerByIDLocked(playerID)
	m.Life = pp.Life - cp.Life
	m.Energy = pp.Energy - cp.Energy
	m.Cards = pp.Hand.Size() - cp.Hand.Size() - 1
	if m.Cards < 0 {
		m.Cards = 0
	}
	after := map[uuid.UUID]*Card{}
	for i := range c.Battlefield.Cards {
		after[c.Battlefield.Cards[i].InstanceID] = &c.Battlefield.Cards[i]
	}
	for i := range pre.Battlefield.Cards {
		b := &pre.Battlefield.Cards[i]
		if b.Controller != playerID || b.InstanceID == cardID {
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
			if b.Name == "City of Brass" && auditTriggersFrom(c, b.InstanceID) > auditTriggersFrom(pre, b.InstanceID) {
				m.Life++ // tapaudit11: only when its trigger exists (not under Harbinger of the Seas)
			}
		}
	}
	sort.Strings(m.Used)
	m.Pool = cp.ManaPool.Total()
	return m
}

func auditScalarOK(a, b auditMetrics) bool {
	return a.Life <= b.Life && a.Sacs <= b.Sacs && a.Cards <= b.Cards && a.Energy <= b.Energy && a.Keep <= b.Keep
}

func auditFill(c *Game, playerID, cardID uuid.UUID, m *auditMetrics) {
	cp := c.playerByIDLocked(playerID)
	// Largest generic cost the sources left pay, pool aside.
	all := func(tapSource) bool { return true }
	pays := func(n int) bool {
		if _, ok := c.autoTapWishedLocked(playerID, ParsedCost{Generic: n}, 0, nil, &autoTapWish{}); ok {
			return true
		}
		_, ok := c.autoTapCostedPooledLocked(cp, nil, ParsedCost{Generic: n}, 0, nil, &autoTapWish{}, all)
		return ok
	}
	lo, hi := 0, 41 // pays(lo) true, pays(hi) false
	for hi-lo > 1 {
		mid := (lo + hi) / 2
		if pays(mid) {
			lo = mid
		} else {
			hi = mid
		}
	}
	m.Left = lo
	j := &heldJudge{g: c, controller: playerID, held: heldCardsFor(c, playerID, cardID), lands: landDropColors(c, playerID), base: map[uuid.UUID]bool{}, probeFull: true}
	j.sources = heldSourceMemo(c, nil)
	m.HeldN = len(j.held)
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

func itoaAudit(n int) string { b, _ := json.Marshal(n); return string(b) }

// AuditReplay restores nothing; it re-runs the probe's cast on g and
// returns the names of the sources used and the pool left.
func AuditReplay(g *Game, playerID, cardID uuid.UUID, params CastSpellParams, lockNames []string) ([]string, int, error) {
	pre := g.Clone()
	var locks []uuid.UUID
	for _, n := range lockNames {
		for i := range pre.Battlefield.Cards {
			c := &pre.Battlefield.Cards[i]
			if c.Name == n && c.Controller == playerID && !c.Tapped {
				locks = append(locks, c.InstanceID)
				break
			}
		}
	}
	c := pre.Clone()
	params.LockedSources = locks
	auditBusy = true
	defer func() { auditBusy = false }()
	if err := c.CastSpell(playerID, cardID, params); err != nil {
		return nil, 0, err
	}
	m := auditMeasure(pre, c, playerID, cardID)
	return append(m.Used, "life="+itoaAudit(m.Life)), m.Pool, nil
}

func AuditSources(g *Game, playerID uuid.UUID) []string {
	var out []string
	for _, s := range gatherWishedSources(g, playerID, nil, &autoTapWish{}) {
		out = append(out, g.sourceNameLocked(s.CardID)+" "+jsonAudit(s.Slots)+" keep="+itoaAudit(int(s.Keep))+" dear="+jsonAudit(dearSource(s))+" rider="+itoaAudit(int(s.RiderRank))+" frozen="+jsonAudit(s.Frozen)+" wanted="+jsonAudit(s.Wanted)+" pain="+itoaAudit(s.Pain))
	}
	return out
}

func jsonAudit(v any) string { b, _ := json.Marshal(v); return string(b) }

// AuditReplayEvents is AuditReplay that also returns the cast's events (probe only).
func AuditReplayEvents(g *Game, playerID, cardID uuid.UUID, params CastSpellParams, lockNames []string) []string {
	pre := g.Clone()
	var locks []uuid.UUID
	for _, n := range lockNames {
		for i := range pre.Battlefield.Cards {
			c := &pre.Battlefield.Cards[i]
			if c.Name == n && c.Controller == playerID && !c.Tapped {
				locks = append(locks, c.InstanceID)
				break
			}
		}
	}
	c := pre.Clone()
	params.LockedSources = locks
	n := len(c.Events)
	auditBusy = true
	defer func() { auditBusy = false }()
	if err := c.CastSpell(playerID, cardID, params); err != nil {
		return []string{err.Error()}
	}
	var out []string
	for _, e := range c.Events[n:] {
		b, _ := json.Marshal(e)
		out = append(out, string(b))
	}
	return out
}

func auditTriggersFrom(g *Game, src uuid.UUID) int {
	n := 0
	for _, it := range g.PendingTriggers {
		if it != nil && it.SourceCardID == src {
			n++
		}
	}
	for _, it := range g.StackMeta {
		if it != nil && it.SourceCardID == src {
			n++
		}
	}
	return n
}

// AuditHeldAfterTapping taps the named sources (probe only) and reports
// the held judge's bitmask and each held card's cost.
func AuditHeldAfterTapping(g *Game, playerID, cardID uuid.UUID, names []string) (uint64, []string) {
	c := g.Clone()
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, n := range names {
		for i := range c.Battlefield.Cards {
			x := &c.Battlefield.Cards[i]
			if x.Name == n && x.Controller == playerID && !x.Tapped {
				x.Tapped = true
				break
			}
		}
	}
	j := &heldJudge{g: c, controller: playerID, held: heldCardsFor(c, playerID, cardID), lands: landDropColors(c, playerID), base: map[uuid.UUID]bool{}, probeFull: true}
	j.sources = heldSourceMemo(c, nil)
	var m uint64
	var costs []string
	for i, h := range j.held {
		j.solves = 0
		if j.payable(h, map[uuid.UUID]bool{}) {
			m |= 1 << uint(i)
		}
		costs = append(costs, h.cost.String())
	}
	return m, costs
}

var auditOldJudge = os.Getenv("TAPAUDIT_OLDJUDGE") != ""

// AuditSourcesRaw lists every candidate with its card id and ability ref (probe only).
func AuditSourcesRaw(g *Game, playerID uuid.UUID) []string {
	var out []string
	for _, s := range gatherTapSources(g, playerID, nil, 0) {
		out = append(out, s.CardID.String()[:8]+" "+g.sourceNameLocked(s.CardID)+" ref="+s.Ref+" one="+s.OneColor+" "+jsonAudit(s.Slots))
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller == playerID && (c.Name == "Forest" || c.Name == "Gift of Paradise" || c.Name == "Plains") {
			out = append(out, "BF "+c.InstanceID.String()[:8]+" "+c.Name+" tapped="+jsonAudit(c.Tapped)+" att="+jsonAudit(c.AttachedTo))
			abs, origins := ManaAbilitiesWithOrigins(*c)
			for i := range abs {
				out = append(out, "   AB "+abs[i].Label+" prod="+abs[i].Produced+" ref="+origins.At(i).Ref+" accepts="+jsonAudit(g.autoTapAbilityAcceptsGatedFor(playerID, *c, abs[i], nil, nil)))
			}
		}
	}
	return out
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

var auditSnow bool

var auditActBusy bool

func auditActFailHook(g *Game, playerID, sourceCardID uuid.UUID, params AbilityParams) {
	dir := os.Getenv("TAPAUDIT_ACTFAIL")
	if dir == "" || auditActBusy {
		return
	}
	auditActBusy = true
	defer func() { auditActBusy = false }()
	c := g.Clone()
	err := c.ActivateAbility(playerID, sourceCardID, params)
	if err == nil || !strings.Contains(err.Error(), "insufficient mana") {
		return
	}
	snap := g.Clone().CaptureSnapshot()
	sb, e2 := json.Marshal(map[string]any{"snapshot": snap, "player": playerID, "source": sourceCardID, "params": params, "err": err.Error()})
	if e2 == nil {
		os.WriteFile(dir+"/ACTFAIL-"+g.ID.String()[:8]+"-"+sourceCardID.String()[:8]+".json", sb, 0o644)
	}
}

func auditCatFailHook(g *Game, playerID, cardID uuid.UUID, index int, params ActivateAbilityParams) {
	dir := os.Getenv("TAPAUDIT_ACTFAIL")
	if dir == "" || auditActBusy {
		return
	}
	auditActBusy = true
	defer func() { auditActBusy = false }()
	c := g.Clone()
	err := c.ActivateCatalogAbility(playerID, cardID, index, params)
	if err == nil {
		return
	}
	snap := g.Clone().CaptureSnapshot()
	sb, e2 := json.Marshal(map[string]any{"snapshot": snap, "player": playerID, "source": cardID, "index": index, "params": params, "err": err.Error()})
	if e2 == nil {
		os.WriteFile(dir+"/CATFAIL-"+g.ID.String()[:8]+"-"+cardID.String()[:8]+".json", sb, 0o644)
	}
}
