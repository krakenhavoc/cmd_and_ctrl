package heuristic

import (
	"fmt"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// attack_punisher.go — #6922: the attacker that sets off an opponent's
// attack-count trigger.
//
// Aurelia, the Law Above: "Whenever a player attacks with three or more
// creatures, you draw a card. Whenever a player attacks with five or
// more creatures, Aurelia deals 3 damage to each of your opponents and
// you gain 3 life." The bot read her as a body. At 2 life it attacked
// with nine creatures and her trigger killed it (B-13026-sw R7); with
// four attackers already lethal it sent a fifth and fed her controller
// 15 life and Archangel of Thune's counters (B-13001-sw R8).
//
// Both rows now declare it: Fires "player_attacks" with AttackersAtLeast
// 3 and 5, and what one firing does for its controller (a card; 3
// damage to each of its controller's opponents and 3 life). The bot
// declares attackers one at a time. With Config.AttackPunishers, when
// the attacker its attack decision picks is the one that brings its
// attackers to such a row's threshold, the firing is priced as gifts
// (giftsValue): the card and the life to the row's controller, the
// damage to the bot and to every other opponent of that player. Then:
//
//   - a firing whose damage is the bot's last life is refused: it
//     resolves when the attack is declared, before any combat damage;
//   - an attacker that joins a kill the attackers already declared make
//     (lethal_push.go's secured seats) is spare, and is not sent when the
//     firing costs the bot anything;
//   - an attacker for a kill still to be made is sent;
//   - any other is sent only when its attack is worth more than the
//     firing costs.
//
// In place of the attacker the bot passes, which ends its declarations
// with the attackers it has.

// attackPunishGifts is what bringing the bot's attackers to n sets off
// on its opponents' permanents, as gifts per seat, and the names of the
// cards that fire. Nil when nothing fires at exactly n.
func (st *state) attackPunishGifts(n int) (map[string]*giftAmounts, []string) {
	var gifts map[string]*giftAmounts
	var names []string
	add := func(seat string) *giftAmounts {
		if gifts == nil {
			gifts = map[string]*giftAmounts{}
		}
		g := gifts[seat]
		if g == nil {
			g = &giftAmounts{}
			gifts[seat] = g
		}
		return g
	}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me {
			continue
		}
		fired := false
		for _, r := range c.AbilityRows {
			pp := r.Purpose
			if r.Kind != "triggered" || pp == nil || pp.Fires != "player_attacks" || pp.AttackersAtLeast != n {
				continue
			}
			fired = true
			g := add(c.Controller)
			g.draws += pp.Draws
			g.lifeGain += pp.LifeGain
			if pp.DamageEachOpponent > 0 {
				for seat, e := range st.evals {
					if !st.sameLife(seat, c.Controller) && e != nil && !e.Eliminated {
						add(seat).damage += pp.DamageEachOpponent
					}
				}
			}
		}
		if fired {
			names = append(names, c.Name)
		}
	}
	return gifts, names
}

// myAttackers counts the bot's creatures already declared as attackers.
func (st *state) myAttackers() int {
	n := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me && c.AttackingTarget != "" {
			n++
		}
	}
	return n
}

// attackPunisherGate checks decideAttack's pick d against the triggers
// the attacker sets off. It returns the pass that ends the declarations,
// and true, when the attacker should stay home.
func (p *Policy) attackPunisherGate(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.AttackPunishers || d.Index < 0 || d.Index >= len(moves) || !plainAttack(moves[d.Index]) || st.myEval == nil {
		return d, false
	}
	pass := -1
	for i := range moves {
		if moves[i].Kind == legal.KindPass {
			pass = i
			break
		}
	}
	if pass < 0 {
		return d, false
	}
	n := st.myAttackers() + 1
	gifts, names := st.attackPunishGifts(n)
	if len(gifts) == 0 {
		return d, false
	}
	stop := func(why string) (aiseat.Decision, bool) {
		return aiseat.Decision{Index: pass, Reason: fmt.Sprintf("attack: a %s attacker sets off %v, %s", ordinal(n), names, why)}, true
	}
	if g := gifts[st.me]; g != nil && g.damage > 0 && !st.myEval.CantLoseLife && st.giftsKill(gifts, st.myEval) {
		return stop("whose damage kills me")
	}
	cost := -p.giftsValue(st, gifts, nil)
	if cost <= 0 {
		return d, false
	}
	ap := decode[attackParams](moves[d.Index].Params)
	atk, def := st.bf[ap.Attacker], st.evals[ap.Target]
	if atk == nil || def == nil {
		return d, false
	}
	// #10353 (attack_punisher_push.go): a push read the sure crack with
	// the whole swing gone before it started.
	pushRead := p.cfg.PunisherPushCut && strings.HasPrefix(d.Reason, "attack: all-in for the kill")
	if who := p.punisherSureCrack(st, gifts, atk, def); who != "" && !pushRead {
		// #10316 (punisher_sure_crack.go): its damage puts the bot in
		// reach of a swing it can't block.
		return stop(fmt.Sprintf("whose damage puts me in reach of %s's unblockable swing", who))
	}
	secured := p.trimLethalPush(st, map[string]bool{def.ID: true})
	if secured[def.ID] {
		return stop("and the kill is made without it")
	}
	if p.lethalPush(st, def) {
		return d, false
	}
	// #8502: a member of a swing priced with this firing
	// (attack_wide_punisher.go).
	if p.widePlanSends(st, moves, d) {
		return d, false
	}
	declared, declaredPower := declaredAgainst(st, def.ID, p.cfg.FocusNeedsValue)
	if v, _ := p.attackValue(st, atk, def, declared, declaredPower); v < cost {
		return stop(fmt.Sprintf("which costs %.2f, more than the attack adds (%.2f)", cost, v))
	}
	return d, false
}

// ordinal is n as "5th".
func ordinal(n int) string {
	switch {
	case n%100 >= 11 && n%100 <= 13:
		return fmt.Sprintf("%dth", n)
	case n%10 == 1:
		return fmt.Sprintf("%dst", n)
	case n%10 == 2:
		return fmt.Sprintf("%dnd", n)
	case n%10 == 3:
		return fmt.Sprintf("%drd", n)
	}
	return fmt.Sprintf("%dth", n)
}
