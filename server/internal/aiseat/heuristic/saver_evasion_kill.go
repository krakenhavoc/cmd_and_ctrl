package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// saver_evasion_kill.go — #8610 (Config.SaverEvasionNeedsKill): a saver's
// protection grant is evasion worth her tap only where the attack it joins
// can kill.
//
// #8454 (saver_idle_tap.go) prices a saver's {T} grant (Mother of Runes,
// Giver of Runes) at emptyActivation where it gains nothing now, and
// counts protection that shuts out every blocker of an attacker's
// defender (grantEvadesBlockers) as a gain. Any such evasion counted,
// however little it adds. judged102, seed 10200102 round 8: heads-up
// against a seat on 40, Mother gave a 1/1 Human protection from blue
// against the one blocker, Y'shtola, for 1 damage (+0.50 under #4302's
// "spare mana in combat" bar). Adeline, a 19/4, stayed home, and Feed the
// Swarm sat in the only opponent's hand. Mother untaps only in her
// controller's untap step (CR 502.3), and a tapped creature can't pay a
// {T} cost (CR 602.5a), so she could save nothing for the turn cycle.
// Seed 10200107 round 4 did the same against Aurelia at a seat on 40.
//
// #7538 (attack_keeps_savers.go) sends her into an attack only for a kill.
// With the switch on, her evasion grant is held to the same test. It
// counts as a gain only when the attack it joins could kill:
//
//   - at a player: the combat damage of every creature of the bot's
//     attacking that player, as if all of it connects (double strike
//     counted), reaches the player's life, or the pick's own damage
//     reaches 21 commander damage from it;
//   - at a planeswalker: the damage of the creatures attacking it reaches
//     its loyalty.
//
// That is the most the attack can do, so where even it kills no one the
// grant only adds a little damage, and her tap waits for a save. An
// attack with infect, toxic or poisonous creatures is left to #8454 as
// before: poison is not life. A grant that saves its pick (grantSave) is
// never held by this.
//
// Off (BaselineConfig and the arena's
// `heuristic-without:SaverEvasionNeedsKill`) any evasion counts, as before.

// evasionShortOfKill reports whether c's attack, made unblockable by a
// saver's protection grant, can kill nothing even with every attacker at
// its target connecting (Config.SaverEvasionNeedsKill).
func (p *Policy) evasionShortOfKill(st *state, c *protocol.CardView) bool {
	if !p.cfg.SaverEvasionNeedsKill || c.AttackingTarget == "" {
		return false
	}
	target := c.AttackingTarget
	dmg := 0
	for i := range st.view.Battlefield.Cards {
		a := &st.view.Battlefield.Cards[i]
		if a.Controller != st.me || a.AttackingTarget != target {
			continue
		}
		if hasKeyword(a, "infect") || hasKeyword(a, "toxic") || hasKeyword(a, "poisonous") {
			return false
		}
		dmg += combatDamage(a)
	}
	if pw := st.bf[target]; pw != nil {
		return dmg < pw.Counters["loyalty"]
	}
	def := st.evals[target]
	if def == nil {
		return false
	}
	if !def.CantLoseLife && dmg >= def.Life {
		return false
	}
	if c.IsCommander {
		cmdrLethal := 21
		if s := st.view.Settings; s != nil && s.CommanderDamage > 0 {
			cmdrLethal = s.CommanderDamage
		}
		for i := range st.view.Seats {
			if s := &st.view.Seats[i]; s.ID == target && s.CommanderDamage[c.InstanceID]+combatDamage(c) >= cmdrLethal {
				return false
			}
		}
	}
	return true
}
