package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// shield_lethal_take.go is #10383, Config.AttackTakeKeepsShield:
// Config.AttackKeepsShield's hold
// (attack_shield_hold.go, #8197) covers a take at an attacker when the
// attack at the bot is lethal and stays lethal without that attacker.
//
// takeStrandsShield waits a cast or an activation that would leave a fog
// uncastable while the declared attack needs the fog, except a take that
// targets an attacking creature: removing an attacker was taken to be a
// save of its own. On look49's seed 474701206 (curated table 2, round 9,
// seq 1409) wubrg-dragons on 3 life, attacked for 10 by seven creatures,
// cast Utter End at the attacking Mikaeus, the Lunarch (+5.22). Its mana
// left Teferi's Protection uncastable (strandedShieldSave 18.80). After
// the Ur-Dragon's and Jegantha's blocks 5 still came, and the seat died
// with the fog in hand.
//
// The exemption now holds only when the take's removal can matter for the
// kill: in an opponent's declare attackers step, an attack whose damage
// after the bot's best blocks (bestBlockedDamage, #10348), plus the
// opponents' ping reach (opponentPingReach), is lethal, and is still
// lethal without the attackers the take targets, is no reason to spend
// the fog's mana. The take is then weighed against the fog's save as any
// other take is. An attack that isn't lethal, and a take whose attacker's
// removal ends the lethal, keep the exemption.
//
// The fog then has to be cast in the blockers step, and #7084's
// takeSpendsHeld (held_spend.go) waited it there: Utter End was held at
// the non-attacking Adeline, Resplendent Cathar (+19.62), and #10293
// keeps a held answer to a commander whose next hit kills the bot at its
// whole price, over Teferi's Protection's lethal save (+18.64). Without
// the fog the bot dies in this combat and the held answer never gets its
// window, so a shield spell is never waited for held mana while the combat
// damage coming at the bot, with blocks known (blocksKnown), kills it.

// takeLeavesLethal reports whether m's removal of the attackers it targets
// leaves the attack at the bot lethal after the bot's best blocks.
func (p *Policy) takeLeavesLethal(st *state, m legal.Move) bool {
	if !p.cfg.AttackKeepsShield || !p.cfg.AttackTakeKeepsShield || !st.attackedAtMe() || st.myEval == nil || st.myEval.CantLoseLife {
		return false
	}
	skip := map[string]bool{}
	for _, t := range decode[struct {
		Targets []targetRef `json:"targets"`
	}](m.Params).Targets {
		if c := st.bf[t.ID]; t.Kind == "card" && c != nil && st.atUs(c.AttackingTarget) {
			skip[t.ID] = true
		}
	}
	life := st.myEval.Life
	reach := st.opponentPingReach()
	if st.bestBlockedDamage(nil)+reach < life {
		return false
	}
	return st.bestBlockedDamage(skip)+reach >= life
}

// takeShieldsLethal reports whether m casts a shield spell while the
// combat damage coming at the bot, with blocks known, kills it.
func (p *Policy) takeShieldsLethal(st *state, m legal.Move) bool {
	if !p.cfg.AttackKeepsShield || !p.cfg.AttackTakeKeepsShield || !p.cfg.PriceShieldSaves || m.Kind != legal.KindCast {
		return false
	}
	cp := decode[castParams](m.Params)
	card := st.castCard(cp)
	if card == nil || !p.shieldSpell(card, cp) {
		return false
	}
	return st.blocksKnown(p.cfg.EvasiveAttackSave) && st.combatKills(nil, 0)
}
