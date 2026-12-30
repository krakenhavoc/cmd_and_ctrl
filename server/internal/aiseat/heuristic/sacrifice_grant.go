package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sacrifice_grant.go is Config.SacrificeKeepsGrants (#7498): a sacrifice
// pick charges a creature for the keywords and anthems it gives the bot's
// other creatures.
//
// judged-539f16f6-1304-s3: told to sacrifice a creature by Kaya's Guile,
// the bot gave up Ainok Bond-Kin over a vanilla 2/2, and its 6/11
// Treebeard, with +1/+1 counters, lost the first strike the Bond-Kin gave
// it. Each creature was priced on its own body and rows.
//
// The view lists the creatures each declared keyword static reaches
// (CardView.KeywordGrants, ADR 0242's amendment), leaving out one that has
// the keyword anyway. With the switch on, giving up the bot's own
// permanent costs what each creature that stays is worth less without the
// keyword; an opponent's creature that loses one counts the other way. An
// edict asked as a choose_cards prompt charges the anthem too
// (ownAnthemLoss), which #7401 counts only on a sacrifice_choice.

// keywordGrantLoss is what the creatures that stay lose in keywords when
// the bot's own c leaves. Creatures in gone leave too and are not counted.
func (p *Policy) keywordGrantLoss(st *state, c *protocol.CardView, gone map[string]bool) float64 {
	if !p.cfg.SacrificeKeepsGrants || c == nil || c.Controller != st.me || c.Unimplemented {
		return 0
	}
	var v float64
	for _, g := range c.KeywordGrants {
		for _, id := range g.Creatures {
			x := st.bf[id]
			if id == c.InstanceID || gone[id] || x == nil || !isCreature(x) || st.grantedElsewhere(c, g.Keyword, id, gone) {
				continue
			}
			i := slices.Index(x.Abilities, g.Keyword)
			if i < 0 {
				continue
			}
			// It untaps and loses its summoning sickness; the keyword is
			// lost for good.
			with := *x
			with.Tapped, with.SummoningSick = false, false
			without := with
			without.Abilities = slices.Delete(slices.Clone(x.Abilities), i, i+1)
			loss := st.w.CreatureValue(&with) - st.w.CreatureValue(&without)
			if x.Controller != st.me {
				loss = -loss
			}
			v += loss
		}
	}
	return v
}

// grantedElsewhere reports whether a permanent other than c that stays
// also gives creature id the keyword.
func (st *state) grantedElsewhere(c *protocol.CardView, keyword, id string, gone map[string]bool) bool {
	for _, o := range st.bfCards() {
		if o.InstanceID == c.InstanceID || gone[o.InstanceID] {
			continue
		}
		for _, g := range o.KeywordGrants {
			if g.Keyword == keyword && slices.Contains(g.Creatures, id) {
				return true
			}
		}
	}
	return false
}

// edictGrantLoss is what the bot's own permanents ids give the creatures
// that stay, in anthems and keywords. Zero with the switch off.
func (p *Policy) edictGrantLoss(st *state, ids []string, lookup func(string) *protocol.CardView) float64 {
	if !p.cfg.SacrificeKeepsGrants {
		return 0
	}
	gone := make(map[string]bool, len(ids))
	for _, id := range ids {
		gone[id] = true
	}
	var v float64
	for _, id := range ids {
		if c := lookup(id); c != nil && c.Controller == st.me {
			v += max(st.ownAnthemLoss(c, gone)+p.keywordGrantLoss(st, c, gone), 0)
		}
	}
	return v
}
