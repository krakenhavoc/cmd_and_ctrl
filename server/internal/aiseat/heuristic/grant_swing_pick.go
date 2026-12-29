package heuristic

import (
	"fmt"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// grant_swing_pick.go is Config.LethalSwingAimsAtGrant (#10081): in an
// opponent's turn, before its attackers are declared, a removal card the
// bot is casting goes at the permanent whose keyword grants make that
// seat's coming attack lethal, when its chosen pick leaves the attack
// lethal and the grant's source removed lets less of it through.
//
// look28's seed 2828202 (mixed table 3), round 7: heuristic2 was on 10
// life in heuristic0's beginning of combat, with The Ur-Dragon, Jegantha
// and three Pests untapped. heuristic0's Archetype of Imagination
// ("Creatures you control have flying. Creatures your opponents control
// lose flying and can't have or gain it.") gave flying to Zimone, Kianne
// and four face-down 2/2s, so none of the bot's creatures could block
// them. The bot cast Infernal Grasp at Zimone (+12.25) over the Archetype
// (+7.83), and the other five swung for 11 at 8 life. Without the
// Archetype nothing of the swing flies, and the bot's five blockers stand
// in front of it.
//
// Nothing before combat tied the pick to the attack coming: bestPickOf
// compares a pick with an attacker only in combat, and #10059's
// lethal_swing_hold.go keeps the card only when its pick can't join the
// swing. CardView.KeywordGrants names the creatures that have a keyword
// from the permanent and not from their own text or a counter, so the
// swing without that permanent is the swing without those keywords
// (unless another permanent grants the same keyword to the same
// creature).
//
// The swing is every creature on the active seat's side that couldAttack
// and isn't barred from attacking, at the bot's untapped creatures
// through crackBackPower, which errs toward lethal. The decision moves to
// the same card at the grant's source when, all of:
//
//   - it is an opponent's turn in the untap, upkeep, draw, precombat main
//     or beginning of combat step, and no opponent's spell is on the stack
//     (the cast may be answering it);
//   - the cast is an instant, not a permanent spell, with one target, an
//     opposing permanent that is a removal pick;
//   - the swing kills the bot, and still does without that pick;
//   - the window offers the same card at a permanent with a keyword grant
//     reaching the swing, and the swing without that permanent and the
//     keywords only it gives lets less through than the chosen pick's.
//     Of several such picks, the one that lets the least through.
//
// Once attackers are declared bestPickOf prices the picks against them.

// grantSwingPick moves decision d to the same card at a keyword grant's
// source that stops more of the coming lethal attack.
func (p *Policy) grantSwingPick(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.LethalSwingAimsAtGrant || st.myTurn || d.Index < 0 || d.Index >= len(moves) || moves[d.Index].Kind != legal.KindCast {
		return d, false
	}
	switch st.step {
	case "untap", "upkeep", "draw", "precombat_main", "begin_combat":
	default:
		return d, false
	}
	active := st.activeID()
	if active == "" || active == st.me || st.shareTeam(active, st.me) || st.grantSwingSpellOnStack() {
		return d, false
	}
	life := st.myLife()
	if life <= 0 {
		return d, false
	}
	cp := decode[castParams](moves[d.Index].Params)
	card := st.castCard(cp)
	pick, ok := st.grantSwingRemovalPick(card, cp)
	if !ok {
		return d, false
	}
	swing := st.grantSwing(active)
	blockers := defenderBlockers(st, st.me)
	if crackBackPower(st, swing, blockers) < life {
		return d, false
	}
	chosen := crackBackPower(st, st.grantSwingWithout(swing, pick), blockers)
	if chosen < life {
		return d, false
	}
	best, bestThrough := -1, chosen
	for i := range moves {
		if i == d.Index || moves[i].Kind != legal.KindCast {
			continue
		}
		ocp := decode[castParams](moves[i].Params)
		if ocp.InstanceID != cp.InstanceID || ocp.AlternativeCost != cp.AlternativeCost || ocp.FromZone != cp.FromZone {
			continue
		}
		src, ok := st.grantSwingRemovalPick(card, ocp)
		if !ok || !grantsReach(src, swing) {
			continue
		}
		if through := crackBackPower(st, st.grantSwingWithout(swing, src), blockers); through < bestThrough {
			best, bestThrough = i, through
		}
	}
	if best < 0 {
		return d, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("the attack coming: %d through at %d life, %d with its grant's source gone (over %s)", chosen, life, bestThrough, moves[d.Index].Label)}, true
}

// grantSwingRemovalPick is the one opposing permanent an instant removal
// cast picks, or false.
func (st *state) grantSwingRemovalPick(card *protocol.CardView, cp castParams) (*protocol.CardView, bool) {
	if card == nil || !isType(card, "instant") || isPermanentSpell(card) {
		return nil, false
	}
	targets := spellTargets(card, cp)
	if len(targets) != 1 || targets[0].Kind != "card" {
		return nil, false
	}
	bc := st.bf[targets[0].ID]
	if bc == nil || bc.Controller == st.me || st.shareTeam(bc.Controller, st.me) || !removalPick(card, cp, targets[0]) {
		return nil, false
	}
	return bc, true
}

// grantSwing is the creatures on the active seat's side that could be
// declared as attackers this turn.
func (st *state) grantSwing(active string) []*protocol.CardView {
	var out []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if (c.Controller == active || st.shareTeam(c.Controller, active)) && couldAttack(c) && !hasRestriction(c, "cant_attack") && !c.PhasedOut {
			out = append(out, c)
		}
	}
	return out
}

// grantsReach reports whether one of src's keyword grants reaches a
// creature of swing.
func grantsReach(src *protocol.CardView, swing []*protocol.CardView) bool {
	in := make(map[string]bool, len(swing))
	for _, c := range swing {
		in[c.InstanceID] = true
	}
	for _, g := range src.KeywordGrants {
		for _, id := range g.Creatures {
			if in[id] {
				return true
			}
		}
	}
	return false
}

// grantSwingWithout is swing with gone removed: gone itself left out,
// and each creature it grants a keyword to without that keyword, unless
// another permanent grants the same keyword to it.
func (st *state) grantSwingWithout(swing []*protocol.CardView, gone *protocol.CardView) []*protocol.CardView {
	drop := map[string]map[string]bool{}
	for _, g := range gone.KeywordGrants {
		kw := strings.ToLower(strings.TrimSpace(g.Keyword))
		for _, id := range g.Creatures {
			if st.otherGrants(gone.InstanceID, id, kw) {
				continue
			}
			if drop[id] == nil {
				drop[id] = map[string]bool{}
			}
			drop[id][kw] = true
		}
	}
	out := make([]*protocol.CardView, 0, len(swing))
	for _, c := range swing {
		if c.InstanceID == gone.InstanceID {
			continue
		}
		kws := drop[c.InstanceID]
		if len(kws) == 0 {
			out = append(out, c)
			continue
		}
		bare := *c
		bare.Abilities = nil
		for _, a := range c.Abilities {
			if !kws[strings.ToLower(strings.TrimSpace(a))] {
				bare.Abilities = append(bare.Abilities, a)
			}
		}
		out = append(out, &bare)
	}
	return out
}

// otherGrants reports whether a permanent other than src grants keyword
// kw to the creature id.
func (st *state) otherGrants(src, id, kw string) bool {
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.InstanceID == src {
			continue
		}
		for _, g := range c.KeywordGrants {
			if strings.ToLower(strings.TrimSpace(g.Keyword)) != kw {
				continue
			}
			for _, cid := range g.Creatures {
				if cid == id {
					return true
				}
			}
		}
	}
	return false
}

// grantSwingSpellOnStack reports whether an opponent's spell is on the
// stack: the cast may be answering it.
func (st *state) grantSwingSpellOnStack() bool {
	for i := range st.view.StackItems {
		if it := &st.view.StackItems[i]; it.Kind == "spell" && it.Controller != st.me && !st.shareTeam(it.Controller, st.me) {
			return true
		}
	}
	for i := range st.view.Stack.Cards {
		if c := &st.view.Stack.Cards[i]; c.Controller != st.me && !st.shareTeam(c.Controller, st.me) {
			return true
		}
	}
	return false
}
