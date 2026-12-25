package heuristic

import (
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// damage_lord_shrink.go is #8073's Config.DamageLordShrink, on top of
// #6901's DamageByKills (damage_kills.go).
//
// A division that kills an anthem lord also takes the lord's bonus off
// the other creatures it reaches. Combat damage is dealt all at once
// (CR 510.2), so a blocker in the same division whose damage falls
// short only by that bonus has lethal damage once the lord is gone and
// dies at the next state-based check (CR 704.5g). Tesak's 5 into Squirrel
// Sovereign and a 4/4 Squirrel Mob: 2 to Sovereign and 3 to Mob kills
// both, but DamageByKills saw only Sovereign die and took 4 to Mob.

// lordToughnessFrom is how much toughness b loses when lord leaves the
// battlefield: lord's declared anthems that reach b, or, with none
// declared, its "other Xs you control get +N/+N" statics that name b.
func (st *state) lordToughnessFrom(lord, b *protocol.CardView) int {
	if lord.InstanceID == b.InstanceID {
		return 0
	}
	if len(lord.Anthems) > 0 {
		n := 0
		for _, a := range lord.Anthems {
			for _, id := range a.Creatures {
				if id == b.InstanceID {
					n += a.Toughness
				}
			}
		}
		return n
	}
	if lord.Controller != b.Controller || !isCreature(b) {
		return 0
	}
	n := 0
	for i := range lord.AbilityRows {
		r := &lord.AbilityRows[i]
		if r.Kind != "static" {
			continue
		}
		m := lordRe.FindStringSubmatch(strings.TrimSpace(r.Label))
		if m == nil {
			continue
		}
		kind := strings.ToLower(m[1])
		if kind != "creature" && !strings.Contains(strings.ToLower(b.TypeLine), kind) {
			continue
		}
		tg, _ := strconv.Atoi(m[3])
		n += tg
	}
	return n
}

// shrunkKills is the price of the blockers in one division that die
// only because a blocker it kills was their lord. dead holds the
// blockers the division kills outright; need is each blocker's lethal
// damage as the prompt gives it.
func (st *state) shrunkKills(cfg Config, ap damageAssignParams, dead map[string]bool, need map[string]int) float64 {
	var lords []*protocol.CardView
	for id := range dead {
		if b := st.bf[id]; b != nil {
			lords = append(lords, b)
		}
	}
	if len(lords) == 0 {
		return 0
	}
	var v float64
	for _, a := range ap.Assignments {
		b := st.bf[a.BlockerID]
		if b == nil || a.Amount <= 0 || b.Controller == st.me || dead[a.BlockerID] {
			continue
		}
		loss := 0
		for _, l := range lords {
			loss += st.lordToughnessFrom(l, b)
		}
		if loss == 0 || a.Amount < need[a.BlockerID]-loss {
			continue
		}
		v += st.blockerKillValue(cfg, b)
		if !cfg.PriceLordAnthems || len(b.Anthems) == 0 {
			v += st.lordBonus(b)
		}
	}
	return v
}
