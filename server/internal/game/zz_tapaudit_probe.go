package game

// LOCAL AUDIT PROBE — not committed (tapaudit7).

import (
	"fmt"

	"github.com/google/uuid"
)

type AuditState struct {
	Life, Energy, Hand, Pool int
	Perms                    map[uuid.UUID]string
	Tapped                   map[uuid.UUID]bool
	Keep                     map[uuid.UUID]int8
	Held                     map[uuid.UUID]string
	MaxGeneric               int
}

func AuditRead(g *Game, controller uuid.UUID, paid uuid.UUID) AuditState {
	g.mu.Lock()
	defer g.mu.Unlock()
	p := g.playerByIDLocked(controller)
	st := AuditState{Perms: map[uuid.UUID]string{}, Tapped: map[uuid.UUID]bool{}, Keep: map[uuid.UUID]int8{}, Held: map[uuid.UUID]string{}}
	if p == nil {
		return st
	}
	st.Life, st.Energy, st.Pool = p.Life, p.Energy, p.ManaPool.Total()
	if p.Hand != nil {
		st.Hand = len(p.Hand.Cards)
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != controller {
			continue
		}
		st.Perms[c.InstanceID] = c.Name
		st.Tapped[c.InstanceID] = c.Tapped
		st.Keep[c.InstanceID] = autoTapKeepRank(c)
	}
	return st
}

// AuditHeld fills Held (payable held cards) and MaxGeneric, after a payment.
func AuditHeld(g *Game, controller uuid.UUID, st *AuditState) {
	g.mu.Lock()
	defer g.mu.Unlock()
	p := g.playerByIDLocked(controller)
	if p == nil {
		return
	}
	memo := NewManaSourceMemo(g)
	j := &heldJudge{g: g, controller: controller, lands: landDropColors(g, controller), sources: memo}
	for _, z := range []*Zone{p.Hand, p.Command} {
		if z == nil {
			continue
		}
		for _, c := range z.Cards {
			if c.ManaCost == "" || c.IsLand() {
				continue
			}
			parsed, err := ParseCost(c.ManaCost)
			if err != nil {
				continue
			}
			h := heldCard{cost: parsed.unfolded()}
			h.cost.XSlots = 0
			j.solves = 0
			if j.payable(h, nil) {
				st.Held[c.InstanceID] = c.Name
			}
		}
	}
	for n := 1; n <= 24; n++ {
		c := ParsedCost{Generic: n}
		if _, ok := g.autoTapWishedLocked(controller, c, 0, nil, &autoTapWish{sources: memo}); ok {
			st.MaxGeneric = n
			continue
		}
		if _, ok := g.autoTapCostedPooledLocked(p, nil, c, 0, nil, &autoTapWish{sources: memo}, nil); ok {
			st.MaxGeneric = n
			continue
		}
		break
	}
}

func AuditName(g *Game, id uuid.UUID) (string, string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	z, pos := g.locateCardLocked(id)
	if z == nil || pos < 0 {
		return "", ""
	}
	return z.Cards[pos].Name, z.Cards[pos].ManaCost
}

var AuditTrace bool

func (g *Game) auditTraceLocked(stage string, plan tapPlan, sources []tapSource) {
	if !AuditTrace {
		return
	}
	name := func(id uuid.UUID) string {
		z, pos := g.locateCardLocked(id)
		if z == nil {
			return "?"
		}
		return z.Cards[pos].Name
	}
	out := stage + ":"
	for _, e := range plan {
		out += fmt.Sprintf(" %s(ref=%v,one=%q)", name(e.CardID), e.Ref, e.OneColor)
	}
	fmt.Println(out)
	for _, s := range sources {
		fmt.Printf("   src %s ref=%v slots=%v keep=%d dear=%v rider=%d\n", name(s.CardID), s.Ref, s.Slots, s.Keep, dearSource(s), s.RiderRank)
	}
}
