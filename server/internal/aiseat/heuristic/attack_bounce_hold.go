package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_bounce_hold.go is #6770's Config.HoldAttackBounce: an instant
// that sweeps only the attacking creatures (Aetherize) is a hold card for
// HoldUpMana (holdup.go).
//
// holdCards knew draws, held removal, shields and counterspells. An
// attackers-only sweep is none of them: it declares no `survive`,
// `protect` or `prevent`, and it answers nothing in the bot's own main
// phase, so the turn plan spent its mana on whatever cleared the bar. In
// C 11000 (#6770) the bot cast Thought Vessel at the leftover bar with
// Aetherize in hand and then took 25 from an Elemental swarm.
//
// It is held the way a shield is against an attack: at the chance an
// opponent who can attack for the bot's life does so before its next
// turn (holdLethalChance, the reach shieldHoldValue reads), for the game
// it saves (shieldLethalSave), less the card. Against a board that
// cannot kill the bot it is no hold card: what a smaller attack costs is
// the life, which the development the mana buys is usually worth more
// than.

// isAttackBounce reports whether card is an instant whose only sweeps
// remove the attacking creatures, with no target.
func isAttackBounce(card *protocol.CardView) bool {
	if card == nil || !isType(card, "instant") || isPermanentSpell(card) || card.Modes != nil {
		return false
	}
	ps := castPurpose(card, castParams{})
	if len(ps.sweeps) == 0 || len(spellTargets(card, castParams{})) > 0 {
		return false
	}
	for i := range ps.sweeps {
		if ps.sweeps[i].Matches != "attacking_creatures" {
			return false
		}
	}
	return true
}

// attackBounceHoldValue is what an attackers-only sweep in hand is
// expected to save before the bot's next turn, as its value when cast and
// the chance it is: zero with no opponent able to attack for the bot's
// life.
func (p *Policy) attackBounceHoldValue(st *state) (float64, float64) {
	if p.lethalAttackReach(st) {
		return shieldLethalSave - st.w.Hand, holdLethalChance
	}
	return 0, 0
}

// attackBounceBoardChance is the chance an opponent attacks with its
// creatures before the bot's next turn, at the bot or at another seat
// (Config.AttackBounceSweepsBoard).
const attackBounceBoardChance = 0.5

// attackBounceBoardValue is Config.AttackBounceSweepsBoard (#6770,
// judged-ff35719f-804-s2): what an attackers-only sweep in hand takes
// when an opponent attacks with every creature that can attack on its
// turn, the best opponent's, less the card, with the chance it does.
//
// HoldAttackBounce held Aetherize only against a board that can attack
// for the bot's life. Aetherize returns every attacking creature,
// whoever it attacks (it names no defender), and a returned token ceases
// to exist (CR 111.7, CR 704.5d). So against twenty tokens it is a
// one-sided wipe of the table's widest board even when that board
// cannot kill the bot: in judged31's window the bot cast Fact or Fiction
// at sorcery speed at 39 life, tapping the Aetherize mana with heuristic1
// on twenty-odd creatures, most of them tokens. The board is priced as
// sweepValue prices a bounce sweep, over the creature tokens of one
// opponent that can be declared as attackers in its next turn: no
// defender and some power. Summoning sickness and tapped tokens do not
// stop it, since they untap and have been under its control since its
// turn began (CR 302.6, CR 502.3). A nontoken creature is left out: it
// comes back from the hand, so returning it is a turn's tempo, and
// counting it at bounceShare held Aetherize against every large board.
func (p *Policy) attackBounceBoardValue(st *state) (float64, float64) {
	if !p.cfg.AttackBounceSweepsBoard {
		return 0, 0
	}
	sweep := []protocol.SweepView{{How: "bounce", Matches: "creatures"}}
	best := 0.0
	for _, o := range st.opps {
		if o == nil || o.Eliminated {
			continue
		}
		spares := map[string]bool{}
		any := false
		for i := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[i]
			if c.Controller == o.ID && c.IsToken && isCreature(c) && c.Power > 0 && !hasKeyword(c, "defender") {
				any = true
				continue
			}
			spares[c.InstanceID] = true
		}
		if !any {
			continue
		}
		if v := st.sweepValueFor(p.cfg, sweep, 0, spares); v > best {
			best = v
		}
	}
	if v := best - st.w.Hand; v > 0 {
		return v, attackBounceBoardChance
	}
	return 0, 0
}

// lethalAttackReach reports whether an opponent's creatures reach the
// bot's life in an attack, half of their non-evasive power blocked when
// the bot has creatures (shieldHoldValue's reading).
func (p *Policy) lethalAttackReach(st *state) bool {
	if p.cfg.HoldCommanderShields && st.cmdrHitReach() {
		// #7116 (commander_shield.go): or by commander damage.
		return true
	}
	if st.myEval == nil || st.myEval.CantLoseLife {
		return false
	}
	return p.attackReach(st) >= st.myEval.Life
}
