package game

// zz_tap100_probe.go — tap100's cast-every-spell auto-tap probe. NEVER
// MERGE. Ported from tap75's payment probe (work/tap75-probe): for one
// card in hand it plans the cast's auto-tap payment as CastSpell would,
// then, on clones, compares that plan with the plans reachable by
// leaving out up to three of the sources it used, on life, sacrifices,
// utility sources tapped, mana left and held cards still payable.

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/google/uuid"
)

var tap100Debug = os.Getenv("TAP100_DEBUG") != ""

type Tap100Metrics struct {
	Life, Sacs, Keep, Left int
	Held                   uint64
	Used                   []string
	usedIDs                []uuid.UUID
}

type Tap100Record struct {
	Card, Cost   string
	Chosen       Tap100Metrics
	Better       Tap100Metrics
	Locks        []string
	Board        []string
	Hand         []string
	HeldNames    []string
	Short        string
}

// Tap100ProbeCast plans cardID's auto-paid cast. status is "cost" (no
// cost read), "refused" (not payable), "free", "ok" or "better" (rec set).
func Tap100ProbeCast(g *Game, playerID, cardID uuid.UUID) (rec *Tap100Record, status string) {
	g.WithWriteLock(func() { rec, status = g.tap100ProbeLocked(playerID, cardID) })
	return
}

func (g *Game) tap100ProbeLocked(playerID, cardID uuid.UUID) (*Tap100Record, string) {
	p := g.playerByIDLocked(playerID)
	var card *Card
	for i := range p.Hand.Cards {
		if p.Hand.Cards[i].InstanceID == cardID {
			card = &p.Hand.Cards[i]
		}
	}
	if card == nil {
		return nil, "cost"
	}
	params := CastSpellParams{AutoTap: true}
	cost, err := g.effectiveCostLocked(p, *card, params)
	if err != nil {
		return nil, "cost"
	}
	spend := g.WithSpellNumberForEffect(ManaSpendForCastParams(*card, params).PaidBy(p.ID))
	excluded := g.castAutoTapExclusionsLocked(p.ID, *card, params)
	cost = g.costAsPaidByExcludingLocked(p.ID, spend, cost, 0, excluded)
	cost, _, err = g.strikePhyrexianLifeLocked(p, card.Name, cost, spend, 0, nil)
	if err != nil {
		return nil, "cost"
	}
	if cost.ManaValue() == 0 {
		return nil, "free"
	}
	prefer := WantedManaSourcesFor(*card)
	pre := g.cloneLocked()
	held := tap100Held(pre, playerID, cardID)
	run := func(locks []uuid.UUID) (Tap100Metrics, bool) {
		c := pre.cloneLocked()
		cp := c.playerByIDLocked(playerID)
		ex := map[uuid.UUID]bool{}
		for k, v := range excluded {
			ex[k] = v
		}
		for _, id := range locks {
			ex[id] = true
		}
		plan, short, ok := c.autoTapFundedLocked(cp, cost, 0, spend.WithLifeOwed(0), ex, prefer)
		if !ok {
			return Tap100Metrics{}, false
		}
		c.materializePlanInLocked(cp, plan, short, spend)
		if _, ok := cp.ManaPool.SpendManaFor(cost, 0, spend); !ok {
			return Tap100Metrics{}, false
		}
		// The cast card leaves the hand.
		for i := range cp.Hand.Cards {
			if cp.Hand.Cards[i].InstanceID == cardID {
				cp.Hand.Cards = append(cp.Hand.Cards[:i:i], cp.Hand.Cards[i+1:]...)
				break
			}
		}
		m := tap100Measure(pre, c, playerID)
		for i, h := range held {
			var hc *Card
			for j := range cp.Hand.Cards {
				if cp.Hand.Cards[j].InstanceID == h {
					hc = &cp.Hand.Cards[j]
				}
			}
			for j := range cp.Command.Cards {
				if cp.Command.Cards[j].InstanceID == h {
					hc = &cp.Command.Cards[j]
				}
			}
			if hc != nil && c.tap100Payable(cp, *hc) {
				m.Held |= 1 << uint(i)
			}
		}
		m.Left = tap100Left(c, cp)
		return m, true
	}
	chosen, ok := run(nil)
	if !ok {
		return nil, "refused"
	}
	if tap100Debug {
		fmt.Printf("DBG %s %s used=%v held=%b left=%d\n", card.Name, cost.String(), chosen.Used, chosen.Held, chosen.Left)
	}
	if len(chosen.usedIDs) == 0 {
		return nil, "nosrc"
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
	var best *Tap100Metrics
	var bestLocks []uuid.UUID
	for d := 0; len(queue) > 0 && d < 48; d++ {
		n := queue[0]
		queue = queue[1:]
		m, ok := run(n)
		if !ok {
			continue
		}
		if tap100Dominates(m, chosen) && (best == nil || tap100Dominates(m, *best)) {
			mm := m
			best, bestLocks = &mm, n
		}
		push(n, m.usedIDs)
	}
	if best == nil {
		return nil, "ok"
	}
	rec := &Tap100Record{Card: card.Name, Cost: cost.String(), Chosen: chosen, Better: *best}
	for _, id := range bestLocks {
		rec.Locks = append(rec.Locks, g.cardNameLocked(id))
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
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
	for _, h := range held {
		rec.HeldNames = append(rec.HeldNames, g.cardNameLocked(h))
	}
	return rec, "better"
}

func (g *Game) tap100Payable(p *Player, card Card) bool {
	params := CastSpellParams{AutoTap: true}
	cost, err := g.effectiveCostLocked(p, card, params)
	if err != nil {
		return false
	}
	spend := g.WithSpellNumberForEffect(ManaSpendForCastParams(card, params).PaidBy(p.ID))
	excluded := g.castAutoTapExclusionsLocked(p.ID, card, params)
	cost = g.costAsPaidByExcludingLocked(p.ID, spend, cost, 0, excluded)
	cost, _, err = g.strikePhyrexianLifeLocked(p, card.Name, cost, spend, 0, nil)
	if err != nil {
		return false
	}
	if p.ManaPool.CanPayFor(cost, 0, spend) {
		return true
	}
	_, _, ok := g.autoTapFundedLocked(p, cost, 0, spend, excluded, WantedManaSourcesFor(card))
	return ok
}

// tap100Held is the nonland hand cards and commanders other than the
// cast card, in order.
func tap100Held(g *Game, playerID, cardID uuid.UUID) []uuid.UUID {
	p := g.playerByIDLocked(playerID)
	var out []uuid.UUID
	for _, c := range p.Hand.Cards {
		if c.InstanceID != cardID && !strings.Contains(c.TypeLine, "Land") {
			out = append(out, c.InstanceID)
		}
	}
	for _, c := range p.Command.Cards {
		out = append(out, c.InstanceID)
	}
	return out
}

func tap100Dominates(a, b Tap100Metrics) bool {
	if a.Life > b.Life || a.Sacs > b.Sacs || a.Keep > b.Keep || a.Left < b.Left {
		return false
	}
	if a.Held&b.Held != b.Held {
		return false
	}
	return a.Life < b.Life || a.Sacs < b.Sacs || a.Keep < b.Keep || a.Left > b.Left || a.Held != b.Held
}

func tap100Measure(pre, c *Game, playerID uuid.UUID) Tap100Metrics {
	var m Tap100Metrics
	pp := pre.playerByIDLocked(playerID)
	cp := c.playerByIDLocked(playerID)
	m.Life = pp.Life - cp.Life
	after := map[uuid.UUID]*Card{}
	for i := range c.Battlefield.Cards {
		after[c.Battlefield.Cards[i].InstanceID] = &c.Battlefield.Cards[i]
	}
	for i := range pre.Battlefield.Cards {
		b := &pre.Battlefield.Cards[i]
		if b.Controller != playerID {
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
			if autoTapKeepRank(pre, b) != keepPlain {
				m.Keep++
			}
			if b.Name == "City of Brass" || b.Name == "Mana Confluence" {
				m.Life++
			}
		}
	}
	sort.Strings(m.Used)
	return m
}

func tap100Left(c *Game, cp *Player) int {
	all := func(tapSource) bool { return true }
	pays := func(n int) bool {
		if _, ok := c.autoTapWishedLocked(cp.ID, ParsedCost{Generic: n}, 0, nil, &autoTapWish{}); ok {
			return true
		}
		_, ok := c.autoTapCostedPooledLocked(cp, ManaPool{}, ParsedCost{Generic: n}, 0, nil, &autoTapWish{}, all)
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
	return lo + cp.ManaPool.Total()
}

func (r *Tap100Record) String() string {
	return fmt.Sprintf("%s %s\n  chosen %+v\n  better %+v (leaving out %v)\n  board %v\n  hand %v\n  held %v",
		r.Card, r.Cost, r.Chosen, r.Better, r.Locks, r.Board, r.Hand, r.HeldNames)
}
