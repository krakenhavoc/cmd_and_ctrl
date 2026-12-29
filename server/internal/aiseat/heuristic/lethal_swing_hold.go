package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// lethal_swing_hold.go is Config.LethalSwingKeepsRemoval (#10059): in an
// opponent's turn, before its attackers are declared, an instant removal
// card isn't spent at a permanent that can't join the attack that kills
// the bot, when the same card at one of the attackers to come would stop
// that kill.
//
// look27's seed 2727403 (precon table 4), round 8: heuristic3 was on 7
// life in heuristic1's precombat main phase, with Bedevil and its mana
// open. heuristic1 could attack with a face-down 2/2, Gnarlwood Dryad and
// another face-down 2/2, 7 power, and the bot had no untapped creature.
// heuristic1 cast Winter, Cynical Opportunist and Yedora, Grave Gardener,
// both summoning sick. The general decision cast Bedevil at Winter (+4.76),
// held_pick.go's atBestPick moved it to Yedora (+13.34), and the three
// attackers dealt exactly 7. Bedevil at the Dryad once they were declared
// would have left the bot on 3.
//
// Nothing before combat tied the cast to the attack coming:
// attack_shield_hold.go (#8197) reads an attack only once it is declared,
// and bestPickOf compares an attacker with the card's best pick only in
// combat. So the card went at the best price, a body that couldn't swing.
//
// The swing is every creature on the active seat's side that couldAttack
// (untapped, not summoning sick or with haste, some power, no defender
// or "can't attack"), at the bot's untapped creatures through
// crackBackPower, which errs toward lethal. The decision passes instead of
// casting when, all of:
//
//   - it is an opponent's turn in the untap, upkeep, draw, precombat main
//     or beginning of combat step, and no opponent's spell is on the stack,
//     nor an ability aimed at the bot, its permanents or a creature of the
//     swing (stackSparesSwingAnswer): a cast in response may be answering
//     it, or the answer may not be there once it resolves. In the seed the
//     window was a response to Obsessive Skinner's +1/+1 counter at Winter,
//     which neither;
//   - the cast is an instant, not a permanent spell, whose every target is
//     an opposing permanent the swing doesn't include and is a removal pick;
//   - the swing kills the bot, and still does without the targets (an
//     anthem's source is a pick that stops it, and is cast as before);
//   - the window offers the same card at one of the swing's creatures,
//     and the swing without that creature doesn't kill the bot. Otherwise
//     the card can't stop the kill and is spent as the decision chose.
//
// Once attackers are declared the hold no longer applies, and bestPickOf
// keeps a lethal attack's answer on the attacker (attackerSaved).

// lethalSwingKeeps passes in place of decision d when d spends a removal
// card that the attack coming needs.
func (p *Policy) lethalSwingKeeps(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.LethalSwingKeepsRemoval || st.myTurn || d.Index < 0 || d.Index >= len(moves) || moves[d.Index].Kind != legal.KindCast {
		return d, false
	}
	switch st.step {
	case "untap", "upkeep", "draw", "precombat_main", "begin_combat":
	default:
		return d, false
	}
	active := st.activeID()
	if active == "" || active == st.me || st.shareTeam(active, st.me) {
		return d, false
	}
	life := st.myLife()
	if life <= 0 {
		return d, false
	}
	cp := decode[castParams](moves[d.Index].Params)
	card := st.castCard(cp)
	if card == nil || !isType(card, "instant") || isPermanentSpell(card) {
		return d, false
	}
	targets := spellTargets(card, cp)
	if len(targets) == 0 {
		return d, false
	}
	swing := st.swingToCome(active)
	if !st.stackSparesSwingAnswer(swing) {
		return d, false
	}
	gone := map[string]bool{}
	for _, t := range targets {
		bc := st.bf[t.ID]
		if t.Kind != "card" || bc == nil || bc.Controller == st.me || st.shareTeam(bc.Controller, st.me) || !removalPick(card, cp, t) {
			return d, false
		}
		for _, c := range swing {
			if c.InstanceID == t.ID {
				return d, false
			}
		}
		gone[t.ID] = true
	}
	blockers := defenderBlockers(st, st.me)
	if crackBackPower(st, swing, blockers) < life || crackBackPower(st, st.swingWithout(swing, gone), blockers) < life {
		return d, false
	}
	stop := p.swingStopper(st, moves, cp.InstanceID, swing, blockers, life)
	if stop < 0 {
		return d, false
	}
	pass := indexOfKind(moves, legal.KindPass)
	if pass < 0 {
		return d, false
	}
	return aiseat.Decision{Index: pass, Reason: fmt.Sprintf("keep it for the lethal attack: %s (%d power at %d life)", moves[stop].Label, crackBackPower(st, swing, blockers), life)}, true
}

// swingToCome is the creatures on the active seat's side that could be
// declared as attackers this turn.
func (st *state) swingToCome(active string) []*protocol.CardView {
	var out []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if (c.Controller == active || st.shareTeam(c.Controller, active)) && couldAttack(c) && !hasRestriction(c, "cant_attack") && !c.PhasedOut {
			out = append(out, c)
		}
	}
	return out
}

// swingWithout is swing less the creatures in gone.
func (st *state) swingWithout(swing []*protocol.CardView, gone map[string]bool) []*protocol.CardView {
	out := make([]*protocol.CardView, 0, len(swing))
	for _, c := range swing {
		if !gone[c.InstanceID] {
			out = append(out, c)
		}
	}
	return out
}

// swingStopper is the index of a cast of the card id at a creature of the
// swing whose removal leaves the swing short of the bot's life, or -1.
func (p *Policy) swingStopper(st *state, moves []legal.Move, id string, swing, blockers []*protocol.CardView, life int) int {
	inSwing := map[string]bool{}
	for _, c := range swing {
		inSwing[c.InstanceID] = true
	}
	for i := range moves {
		if moves[i].Kind != legal.KindCast {
			continue
		}
		cp := decode[castParams](moves[i].Params)
		if cp.InstanceID != id {
			continue
		}
		card := st.castCard(cp)
		if card == nil {
			continue
		}
		targets := spellTargets(card, cp)
		gone := map[string]bool{}
		for _, t := range targets {
			if t.Kind == "card" && inSwing[t.ID] && removalPick(card, cp, t) {
				gone[t.ID] = true
			}
		}
		if len(gone) > 0 && crackBackPower(st, st.swingWithout(swing, gone), blockers) < life {
			return i
		}
	}
	return -1
}

// stackSparesSwingAnswer reports whether what the opponents have on the
// stack leaves the hold nothing to answer now: no spell, and no ability
// that targets the bot, a permanent of its side or a creature of swing.
func (st *state) stackSparesSwingAnswer(swing []*protocol.CardView) bool {
	inSwing := map[string]bool{}
	for _, c := range swing {
		inSwing[c.InstanceID] = true
	}
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller == st.me || st.shareTeam(it.Controller, st.me) {
			continue
		}
		if it.Kind == "spell" {
			return false
		}
		for _, t := range it.Targets {
			if t.ID == st.me || inSwing[t.ID] {
				return false
			}
			if bc := st.bf[t.ID]; bc != nil && (bc.Controller == st.me || st.shareTeam(bc.Controller, st.me)) {
				return false
			}
		}
	}
	for i := range st.view.Stack.Cards {
		if c := &st.view.Stack.Cards[i]; c.Controller != st.me && !st.shareTeam(c.Controller, st.me) {
			// An opponent's spell.
			return false
		}
	}
	return true
}
