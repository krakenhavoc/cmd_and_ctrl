package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// floating_crack.go is #10089's first case: mana already in the pool
// empties at the end of the step (CR 500.4), so a one-shot source whose
// row that mana pays entirely costs nothing when nothing else of the
// bot's could spend it before the step ends.
//
// idleCrack (idle_mana.go) waits with Wayfarer's Bauble on the bot's own
// turn: the mana it would spend is untapped sources, which stay for a
// later cast. Mana in the pool does not stay. In seed 11210101, T5, the
// bot cast the Bauble from Thran Dynamo, {C}{C} floated, and it passed
// with the Bauble's row at −0.60; the {C}{C} emptied and the land came a
// turn later for {2} of next turn's mana. Its hand (Shark Typhoon, a
// Mountain with the land drop made, Pollywog Prodigy {1}{U}) could not
// use colourless mana with no untapped source left.
//
// floatingCrack is that test. The row's whole mana cost is paid from the
// pool's mana that empties: a run a static keeps (ManaPoolRun.Keeps) or
// whose spending is restricted does not count. Nothing else may use the
// pool: no card in hand or the command zone that could be cast in this
// window, and no other activated row on the bot's battlefield, whose
// cost the pool and the bot's untapped sources together could pay. A
// land still to play makes nothing idle, as in idleAfter. The stack is
// empty, so no answer the bot might want is waiting.
//
// It rides on Config.IdleManaNow until the lane that holds config_*
// adds its own switch (#10089).

// floatingCrackOn is the switch floatingCrack reads.
func (p *Policy) floatingCrackOn() bool { return p.cfg.IdleManaNow }

// emptyingPool is the mana in the bot's pool that empties at the end of
// the step and may pay for anything, by colour ("C" for colourless).
func (st *state) emptyingPool() (map[string]int, int) {
	out, n := map[string]int{}, 0
	if st.seat == nil {
		return out, 0
	}
	for _, r := range st.seat.ManaPool {
		if r.Keeps || len(r.Restrictions) > 0 || r.Count <= 0 {
			continue
		}
		out[r.Color] += r.Count
		n += r.Count
	}
	return out, n
}

// floatingCrack reports whether the one-shot source src's row is paid by
// floating mana nothing else could spend this step (see the file
// comment).
func (p *Policy) floatingCrack(st *state, src *protocol.CardView) bool {
	if !p.floatingCrackOn() || st.seat == nil || src == nil || len(src.ActivatedAbilities) != 1 ||
		len(st.view.Stack.Cards) > 0 || len(st.view.StackItems) > 0 {
		return false
	}
	row := &src.ActivatedAbilities[0]
	if row.TapCost && src.Tapped || row.SorcerySpeed && !st.sorcerySpeed {
		return false
	}
	pool, n := st.emptyingPool()
	cost := row.ManaCost
	if row.ChargedManaCost != nil {
		cost = *row.ChargedManaCost
	}
	mv := manaValue(cost, 0)
	if mv == 0 || mv > n {
		return false
	}
	for c, k := range colorPips(cost) {
		if pool[c] < k {
			return false
		}
	}
	if st.myTurn && st.seat.LandsPlayedThisTurn < st.seat.LandDropsPerTurn {
		for i := range st.seat.Hand.Cards {
			if isLand(&st.seat.Hand.Cards[i]) {
				return false
			}
		}
	}
	return !st.poolHasOtherUse(src.InstanceID, pool, n)
}

// poolHasOtherUse reports whether a card the bot could cast in this
// window, or an activated row on its battlefield other than skip's, could
// spend the pool's mana: its colours the pool lacks are within the bot's
// untapped sources, and its whole cost within those and the pool.
func (st *state) poolHasOtherUse(skip string, pool map[string]int, n int) bool {
	pays := func(cost string, extra int) bool {
		need := 0
		for c, k := range colorPips(cost) {
			need += max(0, k-pool[c])
		}
		return need <= st.myMana && manaValue(cost, 0)+extra <= st.myMana+n
	}
	castable := func(c *protocol.CardView) bool {
		return !isLand(c) && (st.sorcerySpeed || isType(c, "instant") || hasKeyword(c, "flash"))
	}
	for i := range st.seat.Hand.Cards {
		if c := &st.seat.Hand.Cards[i]; castable(c) && pays(c.ManaCost, 0) {
			return true
		}
	}
	for i := range st.seat.Command.Cards {
		c := &st.seat.Command.Cards[i]
		if castable(c) && pays(c.ManaCost, 2*st.seat.CommanderCasts[c.InstanceID]) {
			return true
		}
	}
	for id, c := range st.bf {
		if c.Controller != st.me || id == skip {
			continue
		}
		for i := range c.ActivatedAbilities {
			r := &c.ActivatedAbilities[i]
			if (r.TapCost && c.Tapped) || (r.SorcerySpeed && !st.sorcerySpeed) || r.ManaCost == "" {
				continue
			}
			if manaValue(r.ManaCost, 0) > 0 && pays(r.ManaCost, 0) {
				return true
			}
		}
	}
	return false
}
