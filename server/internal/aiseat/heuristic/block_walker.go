package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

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

// walkerSaved is what a block that turns atk's blockers from have into
// gang keeps of the bot's planeswalker atk attacks. ok is false when
// atk is not attacking a planeswalker the bot controls, or the switch
// is off.
func (p *Policy) walkerSaved(st *state, atk *protocol.CardView, have, gang []*protocol.CardView) (float64, bool) {
	if !p.cfg.BlockSavesWalkers || atk == nil || atk.AttackingTarget == "" || atk.AttackingTarget == st.me {
		return 0, false
	}
	var w *protocol.CardView
	for _, c := range st.bf {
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
	for _, c := range st.bf {
		if c.AttackingTarget == w.InstanceID && c.InstanceID != atk.InstanceID {
			others += connects(c, blockersOn(st, c.InstanceID))
		}
	}
	share := func(dmg int) float64 {
		return min(float64(others+dmg)/float64(loyalty), 1)
	}
	without, with := connects(atk, have), connects(atk, gang)
	kept := share(without) - share(with)
	v := 0.0
	if kept > 0 {
		v = kept * st.permanentValue(w)
	}
	// #7139 (Config.BlockKeepsWalkerAlive): a block that keeps the walker
	// on the battlefield keeps all of it.
	if p.cfg.BlockKeepsWalkerAlive {
		v = max(v, walkerAt(st, w, loyalty-others-with)-walkerAt(st, w, loyalty-others-without))
	}
	return v, true
}

// walkerAt is what the bot's planeswalker w is worth on loyalty left:
// nothing at 0 or below, where it goes to the graveyard (CR 704.5i), and
// otherwise its board value with that loyalty.
//
// The share of loyalty a block keeps is linear: 1 of Tezzeret's 5 is a
// fifth of him. But a walker on 1 is still on the battlefield, activates
// next turn and goes up again, while one on 0 is a card gone (and a
// commander walker's tax up by two). Its board value already says so:
// Permanent + Planeswalker for being there, Loyalty for each counter.
// With Config.BlockKeepsWalkerAlive a block is worth at least the
// difference between those two values, so Mirko on the 2/2 that would
// finish Tezzeret (judged-ff83211e-1056-s1), and Lotus Cobra chumping
// the deathtouch Elas il-Kor that would finish Lord Windgrace
// (judged-e9b379f8-716-s2), are declared.
func walkerAt(st *state, w *protocol.CardView, loyalty int) float64 {
	if loyalty <= 0 {
		return 0
	}
	c := *w
	c.Counters = make(map[string]int, len(w.Counters))
	for k, n := range w.Counters {
		c.Counters[k] = n
	}
	c.Counters["loyalty"] = loyalty
	return st.permanentValue(&c)
}
