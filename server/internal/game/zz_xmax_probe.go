package game

// zz_xmax_probe.go — tap25's X-cost audit probe. NEVER MERGE.
//
// At every auto-tapped payment of a cost with {X}, on clones: the
// largest X the planner funds (scanning up from the announced X), and
// whether excluding one or two sources lets the planner fund X+1 where
// it refused with every source available (a planner miss). Also the
// client's opening X estimate (pool + untapped lands and mana
// permanents - 1) for comparison.

import (
	"encoding/json"
	"os"
	"sync"

	"github.com/google/uuid"
)

var (
	xmaxMu   sync.Mutex
	xmaxOut  *os.File
	xmaxBusy bool
	xmaxGame uuid.UUID
	xmaxSeq  = -1
)

func init() {
	if p := os.Getenv("XMAX_OUT"); p != "" {
		if f, err := os.Create(p); err == nil {
			xmaxOut = f
		}
	}
}

type xmaxRecord struct {
	Seq      int      `json:"seq"`
	Game     string   `json:"game"`
	Turn     int      `json:"turn"`
	Kind     string   `json:"kind"`
	Card     string   `json:"card"`
	Cost     string   `json:"cost"`
	Slots    int      `json:"slots"`
	X        int      `json:"x"`
	Max      int      `json:"max"`
	Suggest  int      `json:"suggest"`
	Miss     []string `json:"miss,omitempty"`
	MissX    int      `json:"missx,omitempty"`
	Board    []string `json:"board"`
	Pool0    int      `json:"pool0"`
	Restrict int      `json:"restrict"`
}

func xmaxFunds(pre *Game, pid uuid.UUID, cost ParsedCost, x int, ctx ManaSpendContext, excluded map[uuid.UUID]bool, prefer ManaSourceKinds, extra []uuid.UUID) bool {
	c := pre.cloneLocked()
	cp := c.playerByIDLocked(pid)
	ex := map[uuid.UUID]bool{}
	for k, v := range excluded {
		ex[k] = v
	}
	for _, id := range extra {
		ex[id] = true
	}
	plan, short, ok := c.autoTapFundedLocked(cp, cost, x, ctx, ex, prefer)
	if !ok {
		return false
	}
	c.materializePlanInLocked(cp, plan, short, ctx)
	_, ok = cp.ManaPool.SpendManaFor(cost, x, ctx)
	return ok
}

// xmaxHook is called beside auditPaymentHook. Caller holds g.mu.
func xmaxHook(g *Game, p *Player, locked bool, kind string, paidID uuid.UUID, cost ParsedCost, x int, ctx ManaSpendContext, excluded map[uuid.UUID]bool, prefer ManaSourceKinds) {
	if xmaxOut == nil || p == nil || locked || cost.XSlots == 0 {
		return
	}
	xmaxMu.Lock()
	if xmaxBusy {
		xmaxMu.Unlock()
		return
	}
	xmaxBusy = true
	xmaxMu.Unlock()
	defer func() {
		xmaxMu.Lock()
		xmaxBusy = false
		xmaxMu.Unlock()
	}()
	if g.ID != xmaxGame {
		xmaxGame = g.ID
		xmaxSeq++
	}
	pre := g.cloneLocked()
	rec := xmaxRecord{Seq: xmaxSeq, Game: g.ID.String(), Turn: g.Turn.Round, Kind: kind, Cost: cost.String(), Slots: cost.XSlots, X: x}
	if c, _ := g.findCardAndZoneLocked(paidID); c != nil {
		rec.Card = c.Name
	}
	rec.Pool0 = p.ManaPool.Total()
	for _, tok := range p.ManaPool {
		if len(tok.Restrictions) > 0 {
			rec.Restrict++
		}
	}
	var ids []uuid.UUID
	sug := rec.Pool0
	for i := range g.Battlefield.Cards {
		c := g.Battlefield.Cards[i]
		if c.Controller != p.ID {
			continue
		}
		mana := len(ManaAbilitiesForCard(c)) > 0
		if c.Tapped {
			if mana || c.IsLand() {
				rec.Board = append(rec.Board, "("+c.Name+")")
			}
			continue
		}
		if c.IsLand() || mana {
			sug++
			rec.Board = append(rec.Board, c.Name)
			if !excluded[c.InstanceID] {
				ids = append(ids, c.InstanceID)
			}
		}
	}
	rec.Suggest = sug - 1
	if rec.Suggest < 0 {
		rec.Suggest = 0
	}
	max := x
	for max < x+60 && xmaxFunds(pre, p.ID, cost, max+1, ctx, excluded, prefer, nil) {
		max++
	}
	rec.Max = max
	// A planner miss at max+1: some exclusion funds it.
	try := func(extra []uuid.UUID) bool {
		if xmaxFunds(pre, p.ID, cost, max+1, ctx, excluded, prefer, extra) {
			for _, id := range extra {
				if c, _ := g.findCardAndZoneLocked(id); c != nil {
					rec.Miss = append(rec.Miss, c.Name)
				}
			}
			rec.MissX = max + 1
			return true
		}
		return false
	}
	found := false
	for i := 0; i < len(ids) && !found; i++ {
		found = try([]uuid.UUID{ids[i]})
	}
	if !found && len(ids) <= 14 {
		for i := 0; i < len(ids) && !found; i++ {
			for j := i + 1; j < len(ids) && !found; j++ {
				found = try([]uuid.UUID{ids[i], ids[j]})
			}
		}
	}
	b, _ := json.Marshal(rec)
	xmaxOut.Write(append(b, '\n'))
}
