package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_flanking.go is Config.BlockReadsFlanking (#7141): a creature that
// blocks a flanking attacker fights at -1/-1.
//
// Flanking gives each blocker without flanking -1/-1 as blocks are
// declared, once per instance (CR 702.25a, 702.25b). decideBlock read the
// blockers as they stand before the declaration, so in two judged windows
// it blocked Gustcloak Cavalier (2/2 flanking) for a kill that is not
// there: Glamer Spinners (2/4) rather than kill a Knight of Glory (2/1)
// and live (judged-f00392f8-928-s3), and at 36 life a 1/1 Goblin Army,
// the first half of a "double block to kill" by two 1/1s that both die
// before damage (judged-a36f079e-754-s3).
//
// With the switch on, inside decideBlock only, every group in front of a
// flanking attacker (blockMove, blockersOn) is read as copies shrunk by
// its flanking. A copy at 0 toughness, or whose marked damage is now
// lethal, dies before damage (CR 704.5f, 704.5g): it deals none, it is
// lost whatever the attacker's power, and the attacker's damage goes to
// the others. It still blocked, so an attacker without trample is still
// stopped. A blocker's worth is priced off the card as it is (baseCard).
//
// A trampler is read as assigning 1 to a blocker already dead (toughAbsorb's
// floor), one point better for the bot than the rules. The bot's own
// flanking attackers are not read here.

// blockFlankState is st reading flanking on the attackers' blockers, or
// st itself when the switch is off or no flanking creature attacks. It
// runs after blockAmpState, whose base cards it keeps.
func (p *Policy) blockFlankState(st *state) *state {
	if !p.cfg.BlockReadsFlanking || st == nil || st.view == nil {
		return st
	}
	found := false
	base := map[string]*protocol.CardView{}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.AttackingTarget != "" && flankingCount(c) > 0 {
			found = true
		}
		if c.Controller == st.me && isCreature(c) {
			base[c.InstanceID] = st.baseCard(c)
		}
	}
	if !found {
		return st
	}
	for id, c := range st.blockBase {
		base[id] = c
	}
	next := *st
	next.blockBase = base
	next.blockFlanks = true
	return &next
}

// flankingCount is how many instances of flanking c has: each triggers on
// its own (CR 702.25b).
func flankingCount(c *protocol.CardView) int {
	n := 0
	for _, a := range c.Abilities {
		if strings.EqualFold(strings.TrimSpace(a), "flanking") {
			n++
		}
	}
	return n
}

// flanked is blockers as they fight atk: copies at -1/-1 for each
// instance of flanking on atk, for the ones without flanking. Outside
// blockFlankState's read it is blockers itself.
func (st *state) flanked(atk *protocol.CardView, blockers []*protocol.CardView) []*protocol.CardView {
	if !st.blockFlanks || atk == nil || len(blockers) == 0 {
		return blockers
	}
	n := flankingCount(atk)
	if n == 0 {
		return blockers
	}
	out := make([]*protocol.CardView, len(blockers))
	for i, b := range blockers {
		if hasKeyword(b, "flanking") {
			out[i] = b
			continue
		}
		c := *b
		if base := st.baseCard(b); base.Power != b.Power && b.Controller == st.me {
			// The bot's damage bonus applies to the shrunk power.
			c.Power = ampDamage(max(base.Power-n, 0), b.Colors, damageOnlyAmps(st.ampsOf(st.me)))
		} else {
			c.Power -= n
		}
		c.Toughness -= n
		if diesBeforeDamage(&c) {
			c.Power = 0
		}
		out[i] = &c
	}
	return out
}

// diesBeforeDamage reports whether a shrunk blocker is gone before combat
// damage. Indestructible saves it from marked damage, not from having no
// toughness.
func diesBeforeDamage(c *protocol.CardView) bool {
	return c.Toughness <= 0 || effectiveToughness(c) <= 0 && !hasKeyword(c, "indestructible")
}

// splitFlanked divides a group read under blockFlankState into the
// blockers flanking kills before damage and the rest.
func (st *state) splitFlanked(blockers []*protocol.CardView) (gone, rest []*protocol.CardView) {
	if !st.blockFlanks {
		return nil, blockers
	}
	for _, b := range blockers {
		if diesBeforeDamage(b) {
			gone = append(gone, b)
		} else {
			rest = append(rest, b)
		}
	}
	return gone, rest
}
