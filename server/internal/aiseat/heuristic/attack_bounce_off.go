package heuristic

import (
	"regexp"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_bounce_off.go is Config.AttackBounceOff (#6795, the owner's
// decision of 2026-12-21): an attack that bounces off a blocker.
//
// A bounce-off attack is one the defender can block with a creature
// that survives it and does not kill the attacker: nothing dies and no
// damage gets through. Config.AttackFreeBlocks prices such an attack at
// nothing (attack_blocks.go), so Y'shtola 2/4 into a lone 2/3 was
// passed. The owner's decision narrows that, without removing it:
//
//   - Vigilance and no downside: attack. It costs no blocker, the
//     defender may choose not to block, and it has to respect a combat
//     trick. The attack gets bounceOffVigilance, a small positive value,
//     when nothing about it can cost the bot: no blocker at the seat
//     kills the attacker, alone or with the others (a double block), the
//     move carries no attack cost (an attack tax, life, an exert), no
//     opponent's permanent punishes the attack (an attack-count trigger
//     such as Aurelia's, or a row that fires when a creature attacks its
//     controller), and the attacker forces no sacrifice by attacking
//     (Runaway Carriage, Morkrut Necropod, Rotting Giant).
//   - Attack triggers with value: count that value
//     (attackTriggerValue). The attacker's own "whenever this attacks"
//     rows, the bot's "whenever a creature you control attacks" and
//     "whenever you attack" rows, a saddled Mount's rows and the bot's
//     own attack-count rows are priced by one firing (firingValue, and
//     the bodies of declared tokens), as a saddle prices its payoff. A
//     price that already counts a row is not doubled: Hellrider's
//     DamageDefender is pingPrice's, and a team pump is the kill and
//     crack-back checks'; neither is in firingValue. A trigger fires
//     whichever seat is attacked, so it is added to every attack the
//     bot prices one at a time (not to an all-in, whose price is the
//     kill), and a bounce-off attack does not outbid a damaging one for
//     it: Adeline's Humans made the bounce-off at the seat with Meren
//     worth +1.46 while the damaging attack at another seat kept +0.72.
//   - Neither: the attack stays worth nothing, because without
//     vigilance it only costs the bot a blocker (keepValue).
//
// Such an attack is still below PassThreshold on its own, so, as an
// attack at an open seat is (attack_open_free.go), the best one with a
// price above zero and no downside is sent when no other attack clears
// the bar. Off (the baseline and the arena's `heuristic-nobounceoff`) a
// bounce-off attack is priced as AttackFreeBlocks prices it.

// bounceOffVigilance is what a vigilant bounce-off attack with no
// downside is worth: enough to be sent, too little to outbid any attack
// that deals damage.
const bounceOffVigilance = 0.10

// bounceOff reports whether atk's attack at seat def bounces off: one of
// the blockers the declared attackers leave free survives the block and
// does not kill atk, and no blocker kills atk, alone or with every other
// blocker at the seat. A menace attacker is never one: a single blocker
// cannot stop it.
func (p *Policy) bounceOff(st *state, atk *protocol.CardView, def *SeatEval, declared int) bool {
	if atk == nil || def == nil || hasKeyword(atk, "menace") {
		return false
	}
	var blockers []*protocol.CardView
	for _, c := range defenderBlockers(st, def.ID) {
		if couldBlock(st, def.ID, atk, c) {
			blockers = append(blockers, c)
		}
	}
	if len(blockers)-declared <= 0 {
		return false
	}
	stops := false
	for _, b := range blockers {
		blockerKills, attackerKills := st.soloExchange(atk, b, p.cfg.AttackStrikeOrder)
		if blockerKills {
			return false
		}
		if !attackerKills {
			stops = true
		}
	}
	if len(blockers) >= 2 && gangKills(atk, blockers) {
		// A double block kills it.
		return false
	}
	return stops
}

// bounceOffSafe reports whether attack move m, a bounce-off, has no
// downside beyond the blocks bounceOff already checked: no attack cost
// on the move, no opponent's punisher, and no sacrifice the attacker's
// own attack trigger forces.
func (p *Policy) bounceOffSafe(st *state, m legal.Move, atk *protocol.CardView) bool {
	if c := m.Cost; c != nil && (c.Mana != "" || c.Life > 0 || c.Loyalty != 0 || len(c.Counters) > 0 || c.Hand > 0 ||
		c.Energy > 0 || c.Exert || c.Mill > 0 || c.LibraryExile > 0 || c.Poison > 0 || c.Blight != nil) {
		return false
	}
	if gifts, _ := st.attackPunishGifts(st.myAttackers() + 1); len(gifts) > 0 {
		return false
	}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me || c.Unimplemented {
			continue
		}
		for _, r := range c.AbilityRows {
			if r.Kind == "triggered" && attacksYouRow.MatchString(r.Label) {
				return false
			}
		}
	}
	for _, r := range atk.AbilityRows {
		if r.Kind == "triggered" && !r.Dies && (r.Purpose == nil || !r.Purpose.DeathPayoff) && forcedSacrificeRow.MatchString(r.Label) {
			return false
		}
	}
	return true
}

// attacksYouRow matches an opponent's trigger on a creature attacking
// it or its permanents ("Whenever a creature attacks you, its
// controller loses 1 life"): the wire declares no purpose for those, so
// its label is all there is to read.
var attacksYouRow = regexp.MustCompile(`(?i)attacks you\b|attacks you or a planeswalker`)

// forcedSacrificeRow matches a trigger of the attacker's own that makes
// its controller sacrifice something ("sacrifice it at end of combat",
// "sacrifice another creature or land"), and not one that makes an
// opponent sacrifice ("defending player sacrifices").
var forcedSacrificeRow = regexp.MustCompile(`(?i)\bsacrifice\b`)

// attackTriggerValue is what declaring atk as the bot's next attacker, at
// target, sets off among the bot's own triggered rows, one firing each, priced
// as firingValue and declaredTokenBodies price them. Zero with the
// switch off.
func (p *Policy) attackTriggerValue(st *state, atk *protocol.CardView, target string) float64 {
	if !p.cfg.AttackBounceOff || atk == nil || st.view == nil {
		return 0
	}
	n := st.myAttackers() + 1
	var v float64
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || c.Unimplemented {
			continue
		}
		for ri := range c.AbilityRows {
			r := &c.AbilityRows[ri]
			pp := r.Purpose
			if r.Kind != "triggered" || pp == nil {
				continue
			}
			fires := false
			switch pp.Fires {
			case "self_attacks":
				fires = c.InstanceID == atk.InstanceID
			case "saddled_attacks":
				fires = c.InstanceID == atk.InstanceID && atk.Saddled
			case "creature_attacks":
				// #8385: Sanctum Seeker's fires on a Vampire's attack only.
				fires = spellOfFiresSubtype(atk, pp.FiresSubtype)
			case "you_attack":
				fires = n == 1
				if pp.AttackerMinPower > 0 {
					fires = p.conditionalRowFires(st, pp, atk, target)
				}
			case "you_attack_player":
				fires = p.conditionalRowFires(st, pp, atk, target)
			case "player_attacks":
				fires = pp.AttackersAtLeast == n
			}
			if !fires {
				continue
			}
			once := st.firingValue(p.cfg, pp) + st.declaredTokenBodies(p.cfg, pp)
			// #8698 (attack_sacrifice.go): Yuma's land for a card.
			once += p.attackSacrificeValue(st, c, pp)
			// #7638: Giggling Skitterspike's power to each opponent.
			once += float64(st.countedAttackDamage(c, pp)*len(st.opps)) * p.cfg.DamageToOpponent
			// #7381: tokens counted off the source as it fires (Jacked
			// Rabbit's, one per point of power).
			if p.cfg.AttackCountedTokens && pp.TokensCounted != "" {
				once += st.countedTokensValue(c, pp)
			}
			if pp.PerOpponent {
				once *= float64(len(st.opps))
			}
			// #8699: the token copy's entry damage (attack_copy_entry.go).
			if pp.Fires == "self_attacks" && pp.CopiesCreature != nil {
				once += p.copyEntryValue(st, atk)
			}
			v += once
		}
	}
	return v
}

// bounceOffValue is what Config.AttackBounceOff adds to atk's attack at
// def for bouncing off, and the reason's suffix: bounceOffVigilance for
// a vigilant attacker with no downside, else nothing. False when the
// attack does not bounce off or the switch is off.
func (p *Policy) bounceOffValue(st *state, m legal.Move, atk *protocol.CardView, def *SeatEval, declared int) (float64, string, bool) {
	if !p.cfg.AttackBounceOff || !p.bounceOff(st, atk, def, declared) {
		return 0, "", false
	}
	if hasKeyword(atk, "vigilance") && p.bounceOffSafe(st, m, atk) {
		return bounceOffVigilance, " (bounces off, vigilant)", true
	}
	return 0, " (bounces off)", true
}
