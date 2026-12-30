package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_early_growth.go is Config.BlockEarlyGrowth (#7477): a block is
// priced against the attacker as it is when regular damage is dealt.
//
// With a first striker in the combat there are two combat damage steps
// (CR 510.4). A creature destroyed in the first one is put into the
// graveyard, and the abilities that its death triggers are put on the
// stack, before the active player gets priority in that step (CR
// 510.3a, 704.3), so they resolve before the second step.
//
// In the bot27 audit (seed 7550107, round 10, seat 3) a Saproling
// chumped Edgar Markov, 6/6 with first strike, and Brightcap Badger and
// Bello (3 power each) double-blocked Yahenni, Undying Partisan, 6/6, to
// kill it. The Saproling died in the first step, Yahenni's "whenever a
// creature an opponent controls dies, put a +1/+1 counter on Yahenni"
// made it 7/7, and it lived and killed both.
//
// With the switch on, decideBlock reads a copy of the board on which
// each attacker that deals only regular damage has the +1/+1 counters
// that the blocks already declared put on it in the first step: for each
// creature that dies there, the declared counters of every row that sees
// its death (an opponent_creature_dies or a death_payoff row's
// SourceCounters on the row's own source, a death_payoff row's
// TeamCounters on its controller's creatures), one more time for each
// death_extra_triggers.
//
// A block whose own first strikers kill the attacker in the first step
// is priced against it as it is on the board (beforeGrowth): it is gone
// before the counters come. What the attacker is worth does not change
// either (baseCard). Not read: an attacker with first strike or double
// strike, whose first hit comes before the counters; and a new block
// that would itself feed an attacker blocked earlier.

// earlyDeaths is the creatures the declared blocks kill in the
// first-strike damage step. An attacker's controller divides its damage
// as it likes (CR 510.1c), so a first-striking attacker is read as
// killing as many of its blockers as its power can.
func (st *state) earlyDeaths() []*protocol.CardView {
	var out []*protocol.CardView
	seen := map[string]bool{}
	add := func(c *protocol.CardView) {
		if !seen[c.InstanceID] {
			seen[c.InstanceID] = true
			out = append(out, c)
		}
	}
	for i := range st.view.Battlefield.Cards {
		a := &st.view.Battlefield.Cards[i]
		if a.AttackingTarget == "" {
			continue
		}
		blockers := blockersOn(st, a.InstanceID)
		if len(blockers) == 0 {
			continue
		}
		if diesFirst(a, blockers) {
			add(a)
		}
		if !firstStrikes(a) {
			continue
		}
		slices.SortStableFunc(blockers, func(x, y *protocol.CardView) int { return lethalFrom(a, x) - lethalFrom(a, y) })
		left := combatPower(a)
		for _, b := range blockers {
			if need := lethalFrom(a, b); need > 0 && need <= left {
				left -= need
				add(b)
			}
		}
	}
	return out
}

// earlyGrowth is the +1/+1 counters the deaths in dying put on c before
// regular damage.
func (st *state) earlyGrowth(c *protocol.CardView, dying []*protocol.CardView) int {
	if c.CantHaveCounters {
		return 0
	}
	n := 0
	for i := range st.view.Battlefield.Cards {
		src := &st.view.Battlefield.Cards[i]
		if src.Controller != c.Controller || src.Unimplemented {
			continue
		}
		for j := range src.AbilityRows {
			r := &src.AbilityRows[j]
			pp := r.Purpose
			if r.Kind != "triggered" || pp == nil {
				continue
			}
			opposing := pp.Fires == "opponent_creature_dies"
			if !opposing && !pp.DeathPayoff {
				continue
			}
			per := 0
			if src.InstanceID == c.InstanceID {
				per += pp.SourceCounters
			}
			if pp.TeamCounters > 0 && (pp.TeamSubtype == "" || hasSubtypeWord(c, strings.ToLower(pp.TeamSubtype))) {
				per += pp.TeamCounters
			}
			if per <= 0 {
				continue
			}
			for _, d := range dying {
				sees := d.Controller == src.Controller || pp.DeathPayoffAnyCreature
				if opposing {
					sees = d.Controller != src.Controller
				}
				if sees && !(pp.DeathPayoffOthersOnly && d.InstanceID == src.InstanceID) {
					n += per * (1 + st.seatDeathExtraTriggers(src.Controller))
				}
			}
		}
	}
	return n
}

// earlyGrowthState is st with the first step's counters on the attackers
// that deal regular damage, or st itself when the switch is off or no
// attacker gets any. The view is a copy; st is not touched.
func (p *Policy) earlyGrowthState(st *state) *state {
	if !p.cfg.BlockEarlyGrowth || st == nil || st.view == nil {
		return st
	}
	dying := st.earlyDeaths()
	if len(dying) == 0 {
		return st
	}
	grown := map[string]int{}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.AttackingTarget == "" || firstStrikes(c) || !isCreature(c) || containsCard(dying, c) {
			continue
		}
		if n := st.earlyGrowth(c, dying); n > 0 {
			grown[c.InstanceID] = n
		}
	}
	if len(grown) == 0 {
		return st
	}
	cards := append([]protocol.CardView(nil), st.view.Battlefield.Cards...)
	view := *st.view
	view.Battlefield.Cards = cards
	next := *st
	next.view = &view
	next.bf = make(map[string]*protocol.CardView, len(st.bf))
	for _, c := range st.bfCards() {
		id := c.InstanceID
		next.bf[id] = c
	}
	next.blockBase = make(map[string]*protocol.CardView, len(st.blockBase)+len(grown))
	for id, c := range st.blockBase {
		next.blockBase[id] = c
	}
	next.ungrown = make(map[string]*protocol.CardView, len(grown))
	for i := range cards {
		c := &cards[i]
		if n := grown[c.InstanceID]; n > 0 {
			was := &st.view.Battlefield.Cards[i]
			next.ungrown[c.InstanceID] = was
			if next.blockBase[c.InstanceID] == nil {
				next.blockBase[c.InstanceID] = was
			}
			c.Power += n
			c.Toughness += n
		}
		next.bf[c.InstanceID] = c
	}
	return &next
}

// beforeGrowth is the attacker blockers face: atk without the first
// step's counters when their first strike destroys it in that step.
func (st *state) beforeGrowth(atk *protocol.CardView, blockers []*protocol.CardView) *protocol.CardView {
	if was := st.ungrown[atk.InstanceID]; was != nil && diesFirst(was, blockers) {
		return was
	}
	return atk
}
