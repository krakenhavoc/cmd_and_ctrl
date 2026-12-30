package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// granted_mana.go is #9899's Config.SacrificeReadsGrantedMana: a
// permanent that grants mana abilities to others (Ring of Unity's
// "Artifacts you control have '{T}: Add {C}{C}.'", Cryptolith Rite)
// takes those abilities with it when it is sacrificed.
//
// On the battlefield each granted row already names its grantor
// (ManaAbilityView.GrantedBy, ADR 0093 Decision 8), and repeatableMana
// reads it on the permanent that carries it: a Signet under the Ring
// makes {C}{C}. But a sacrifice priced the Ring by its own {C}{C} alone.
// In seed 2930701, turn 11, Deadly Dispute offered sacrificing Arcane
// Signet and sacrificing Ring of Unity at +1.20 each, although losing the
// Ring also cut the Signet back to its own mana. And the spare-rock test
// (spare_mana.go) counted the Signet's granted {C}{C} among the mana left
// after the Ring was gone.
//
// So a sacrifice is charged Weights.ManaPerExtra for each mana a turn the
// bot's other permanents lose with the rows it grants, and the mana left
// after a sacrifice leaves out every row a sacrificed permanent grants.
// The cast half (what the Ring would add before it is out) is not read
// here: the hand view does not declare a grant.

// repeatableManaWithout is repeatableMana of c leaving out every mana
// row granted by a permanent `gone` reports.
func repeatableManaWithout(c *protocol.CardView, gone func(id string) bool) int {
	if c == nil {
		return 0
	}
	granted := false
	for i := range c.ManaAbilities {
		if g := c.ManaAbilities[i].GrantedBy; g != nil && gone(g.ID) {
			granted = true
			break
		}
	}
	if !granted {
		return repeatableMana(c)
	}
	own := *c
	own.ManaAbilities = nil
	for _, ab := range c.ManaAbilities {
		if g := ab.GrantedBy; g != nil && gone(g.ID) {
			continue
		}
		own.ManaAbilities = append(own.ManaAbilities, ab)
	}
	if len(own.ManaAbilities) == 0 {
		// repeatableMana counts a land with no rows as one mana; a
		// permanent whose only rows were granted makes none.
		return 0
	}
	return repeatableMana(&own)
}

// grantedManaLost is the mana a turn c's controller's other permanents
// lose with the rows c grants them, leaving out those in paid, which go
// too.
func (st *state) grantedManaLost(c *protocol.CardView, paid []string) int {
	isC := func(id string) bool { return id == c.InstanceID }
	n := 0
	for _, o := range st.bfCards() {
		if o.Controller != c.Controller || o.InstanceID == c.InstanceID || slices.Contains(paid, o.InstanceID) {
			continue
		}
		n += repeatableMana(o) - repeatableManaWithout(o, isC)
	}
	return n
}

// grantedManaCost is what sacrificing c, with the rest of paid, costs in
// the mana it grants: Weights.ManaPerExtra a mana a turn.
func (p *Policy) grantedManaCost(st *state, c *protocol.CardView, paid []string) float64 {
	if !p.cfg.SacrificeReadsGrantedMana {
		return 0
	}
	return st.w.ManaPerExtra * float64(st.grantedManaLost(c, paid))
}
