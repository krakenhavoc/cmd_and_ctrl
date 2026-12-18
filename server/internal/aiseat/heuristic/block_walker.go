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
	kept := share(connects(atk, have)) - share(connects(atk, gang))
	if kept <= 0 {
		return 0, true
	}
	return kept * st.permanentValue(w), true
}
