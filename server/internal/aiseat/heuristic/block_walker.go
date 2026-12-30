package heuristic

import (
	"maps"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_walker.go is Config.BlockSavesWalkers (#6899): a block in front
// of an attacker aimed at the bot's own planeswalker is priced by the
// loyalty it keeps, not by life.
//
// decideBlock priced the damage a block stops at the bot's marginal
// life whatever the attacker was aimed at. Combat damage to a
// planeswalker removes loyalty (CR 120.3c), not life, and one with none
// left goes to the graveyard (CR 704.5i). At 54 life a Thopter token in
// front of Butcher of Malakir saved five points worth almost nothing,
// so the bot took no blocks and lost a 4-loyalty Tezzeret the Seeker
// (judged-221bc386-1428-s2).
//
// With the switch on, the damage a block stops on an attacker at the
// bot's planeswalker is worth the share of the walker it keeps: the
// walker's board value times the share of its loyalty the attackers at
// it remove with the block, less that share without it (all of it at
// or past its loyalty). What the other attackers at the same walker
// already remove counts first, so a block that only trims overkill is
// worth nothing. This is the mirror of attack_walker.go's price.
//
// The share undersells a walker the block keeps alive on little loyalty
// (#7139, Config.BlockKeepsWalkerAlive). Veyran (4) and Archmage Emeritus
// (2) attacked a Tezzeret on 5; Mirko could block the Archmage and live,
// leaving Tezzeret on 1, and the share of that was a fifth of a walker
// (judged-ff83211e-1056-s1). But a walker on 1 loyalty is still a walker,
// which activates next turn, and the evaluation prices it so: a flat value
// plus a little a counter. So a block that turns its death off is worth
// the walker's board value at the loyalty it is left on, when that is
// more than the share.
//
// Blocks are declared one at a time, each the best single move, so the one
// creature that could keep the walker was spent elsewhere first: at 37 the
// only flier, a Faerie Rogue token, joined a double block that Blood
// Artist could have filled, and Angelic Sell-Sword killed Sorin (blocks1
// t01w10). With the switch on, when a single creature is the only one
// whose block for the walker is worth making, its block of any other
// attacker is charged what the best other creature's block there is
// worth. Taking the walker's attacker first then leaves that block to the
// other creature. Not at a desperate total, where life comes first.

// walkerSaved is what a block that turns atk's blockers from have into
// gang keeps of the bot's planeswalker atk attacks. ok is false when
// atk is not attacking a planeswalker the bot controls, or the switch
// is off.
func (p *Policy) walkerSaved(st *state, atk *protocol.CardView, have, gang []*protocol.CardView) (float64, bool) {
	if !p.cfg.BlockSavesWalkers || atk == nil {
		return 0, false
	}
	return p.walkerKept(st, atk, connects(atk, have), connects(atk, gang))
}

// walkerKept is what the bot's planeswalker atk attacks is worth more to
// the bot when atk deals it after instead of before damage. ok is false
// when atk is not attacking a planeswalker the bot controls.
func (p *Policy) walkerKept(st *state, atk *protocol.CardView, before, after int) (float64, bool) {
	if atk.AttackingTarget == "" || atk.AttackingTarget == st.me {
		return 0, false
	}
	var w *protocol.CardView
	for _, c := range st.bfCards() {
		if c.InstanceID == atk.AttackingTarget {
			w = c
			break
		}
	}
	if w == nil || w.Controller != st.me || !isType(w, "planeswalker") {
		return 0, false
	}
	loyalty := w.Counters["loyalty"]
	if loyalty <= 0 {
		return 0, true
	}
	others := 0
	for _, c := range st.bfCards() {
		if c.AttackingTarget == w.InstanceID && c.InstanceID != atk.InstanceID {
			others += connects(c, blockersOn(st, c.InstanceID))
		}
	}
	share := func(dmg int) float64 {
		return min(float64(others+dmg)/float64(loyalty), 1)
	}
	kept := share(before) - share(after)
	if kept <= 0 {
		return 0, true
	}
	// #7913 (block_walker_cost.go): what the walker cost, under its flat
	// part.
	floor := p.walkerCostFloor(st, w)
	v := kept * (st.permanentValue(w) + floor)
	if left := loyalty - others - after; p.cfg.BlockKeepsWalkerAlive && left > 0 && share(before) >= 1 {
		alive := *w
		alive.Counters = maps.Clone(w.Counters)
		alive.Counters["loyalty"] = left
		v = max(v, st.permanentValue(&alive)+floor)
	}
	return v, true
}

// blockCand is one block decideBlock scored: move i blocks atk with
// adding, and walker marks a block that keeps loyalty.
type blockCand struct {
	i      int
	atk    *protocol.CardView
	adding []*protocol.CardView
	v      float64
	lead   float64
	reason string
	walker bool
	// calm is v with the damage it saves priced on the life curve alone,
	// chump marks a block that only keeps life, and kills one
	// that kills the attacker (block_calm_trade.go, #7502).
	calm         float64
	chump, kills bool
}

// chargeWalkerKeepers charges the only creature whose block for the bot's
// planeswalker is worth making, on every other attacker, the value of the
// best block another creature could make there.
func chargeWalkerKeepers(cands []blockCand) {
	keeps := map[string]map[string]bool{} // walker's attacker -> creatures
	for _, c := range cands {
		if c.walker && c.v > 0 && len(c.adding) == 1 {
			if keeps[c.atk.InstanceID] == nil {
				keeps[c.atk.InstanceID] = map[string]bool{}
			}
			keeps[c.atk.InstanceID][c.adding[0].InstanceID] = true
		}
	}
	charge := make([]float64, len(cands))
	for i, c := range cands {
		keeper := false
		for atk, by := range keeps {
			if atk == c.atk.InstanceID || len(by) != 1 {
				continue
			}
			for _, b := range c.adding {
				keeper = keeper || by[b.InstanceID]
			}
		}
		if !keeper {
			continue
		}
		for _, o := range cands {
			if o.atk.InstanceID != c.atk.InstanceID || o.v <= charge[i] {
				continue
			}
			shared := false
			for _, b := range o.adding {
				shared = shared || containsCard(c.adding, b)
			}
			if !shared {
				charge[i] = o.v
			}
		}
	}
	for i := range cands {
		cands[i].v -= charge[i]
	}
}
