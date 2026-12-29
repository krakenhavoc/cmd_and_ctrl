package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_walker.go: an attack at an opponent's planeswalker, priced by
// the loyalty it removes (Config.AttackPlaneswalkers, #6633).
//
// The enumerator offers an attack at every planeswalker an opponent
// controls (CR 508.1b), but decideAttack priced an attack by the seat it
// hit (st.evals[target]) and skipped every target that was not a seat. So
// the bot never attacked a planeswalker: a 2/2 with no opponent able to
// block it went at a player on 41 rather than at a Teferi on 1 loyalty
// that would take extra turns (judged-9dcccd09-726-s3).
//
// Combat damage to a planeswalker removes that many loyalty counters
// (CR 120.3c), and one with none left goes to its owner's graveyard
// (CR 704.5i). That is the price burn already pays at a planeswalker
// (DamageByLethality, target_purpose.go): the share of its loyalty
// removed, all of it at or above its loyalty, of the planeswalker's
// board value, times RemovalConfidence and the leader's boost. Power the
// bot has already sent at the same planeswalker counts against its
// loyalty, so a second attacker adds only what is left.
//
// The walker's controller defends it (CR 506.2, 509.1a): its untapped
// creatures can block, and a block keeps the loyalty as well as
// whatever the blocker kills. The price is the removal less the
// defender's best block, as attackValue prices a block at a player.

// walkerAttackValue is what attacking planeswalker w with atk is worth.
// ok is false when w is not an opposing planeswalker this rule prices.
func (p *Policy) walkerAttackValue(st *state, atk, w *protocol.CardView) (float64, string, bool) {
	if !p.cfg.AttackPlaneswalkers || atk == nil || w == nil || !isType(w, "planeswalker") ||
		w.Controller == st.me || w.Controller == "" {
		return 0, "", false
	}
	def := st.evals[w.Controller]
	if def == nil || def.Eliminated {
		return 0, "", false
	}
	power := combatPower(atk)
	if power <= 0 || protectedFrom(w, atk) {
		return 0, "nothing to a planeswalker", true
	}
	// The defender's creatures that can block atk, and how many of them
	// the bot's attackers declared elsewhere at the same seat leave free.
	blockers, declared, free := p.walkerBlockers(st, atk, w)

	left := w.Counters["loyalty"]
	if p.cfg.AttackWalkerGangs {
		// #7332: power already sent counts only past the blocks the
		// defender can still make (attack_walker_gang.go).
		left = gangLoyaltyLeft(st, w, atk, free)
	} else {
		for i := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[i]
			if c.Controller == st.me && c.AttackingTarget == w.InstanceID && c.InstanceID != atk.InstanceID {
				left -= combatPower(c)
			}
		}
	}
	if left <= 0 || p.walkerDoomed(st, atk, w) {
		return 0, "the planeswalker is already dead", true
	}
	share := 1.0
	if power < left {
		share = float64(power) / float64(left)
	}
	value := st.permanentValue(w)
	kill := st.commanderRemovalValue(p.cfg, w, value) * p.cfg.RemovalConfidence * st.leaderBoost(p.cfg, w.Controller)
	// #9180: a trampler no block stops (attack_walker_trample.go).
	if up, ok := p.certainWalkerKill(st, atk, w, blockers); ok && (len(blockers) > 0 || share < 1) {
		v := p.certainWalkerKillValue(st, atk, up, blockers, kill)
		// A block may still kill it: other attackers may share the kill.
		if gv, why, ok := p.walkerGangValue(st, atk, w, blockers, free, kill); ok && gv > v {
			return gv, why, true
		}
		return v, fmt.Sprintf("attack planeswalker: kills %s past %d blocker(s)", w.Name, len(blockers)), true
	}
	v := p.walkerLoyaltyValue(st, w, power, left)
	reason := fmt.Sprintf("%d of %s's %d loyalty", min(power, left), w.Name, left)
	if share >= 1 {
		reason = "kills " + w.Name
	}

	// The defender's best block: the loyalty it keeps, plus the
	// attacker it kills, less the blocker it loses.
	// #8317 (held_steals.go): a Sower holding a card is worth a block,
	// whatever the other attackers draw.
	// #10004 (attack_walker_exposed.go): nor a blocker that kills it free.
	if len(blockers) == 0 || len(blockers) <= declared && !hasKeyword(atk, "menace") && !p.holderExposed(st, atk, blockers) && !p.walkerFreeKill(st, atk, blockers) {
		return v, "attack planeswalker: " + reason + ", undefended", true
	}
	worst := p.walkerBestBlock(st, atk, blockers, v, 0)
	if worst <= 0 {
		return v, "attack planeswalker: " + reason + ", blockers can't profit", true
	}
	// #7332: with other attackers, the kill past the blockers
	// (attack_walker_gang.go).
	if gv, why, ok := p.walkerGangValue(st, atk, w, blockers, free, kill); ok && gv > v-worst {
		return gv, why, true
	}
	return v - worst, "attack planeswalker: " + reason + ", blocked at a loss", true
}

// attacksAtWalkersOf counts the bot's attackers already declared at a
// planeswalker the seat controls: they draw its blockers too.
func attacksAtWalkersOf(st *state, seat string) int {
	n := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || c.AttackingTarget == "" {
			continue
		}
		if w := st.bf[c.AttackingTarget]; w != nil && w.Controller == seat && isType(w, "planeswalker") {
			n++
		}
	}
	return n
}

// walkerAttack prices one attack move at a planeswalker inside
// decideAttack, with the checks a seat's attack gets: no walker while
// the swing kills its controller (the kill is the attack), the reserve
// kept home at low life, the attack tax, and what the attacker is worth
// on defence until the bot untaps.
func (p *Policy) walkerAttack(st *state, m legal.Move, atk *protocol.CardView, home []*protocol.CardView,
	push, secured map[string]bool, keepHome, available int) (float64, string, bool) {
	ap := decode[attackParams](m.Params)
	w := st.bf[ap.Target]
	v, reason, ok := p.walkerAttackValue(st, atk, w)
	if !ok || push[w.Controller] || secured[w.Controller] {
		return 0, "", false
	}
	// #7611: a vigilant bounce-off (attack_walker_bounce.go).
	if bv, bounce := p.walkerBounceOff(st, m, atk, w); bounce && bv > v {
		v = bv
		reason += " (bounces off, vigilant)"
	}
	// #7284: the reserve yields to a certain kill (attack_reserve_walker.go).
	if keepHome > 0 && available <= keepHome && !hasKeyword(atk, "vigilance") && !p.reserveYieldsToWalkerKill(st, atk, w, home) {
		return 0, "", false
	}
	if tax := attackTaxValue(m); tax > 0 {
		v -= float64(tax) * p.cfg.AttackTaxPenalty
		reason += fmt.Sprintf(" (pays %d)", tax)
	}
	if k := p.keepValue(st, home, atk); k > 0 {
		v -= k
		reason += fmt.Sprintf(" (needed at home −%.2f)", k)
	}
	// #7191: the casts its mana pays for (attack_cast_mana.go).
	if k := p.castManaCost(st, []*protocol.CardView{atk}); k > 0 {
		v -= k
		reason += fmt.Sprintf(" (its mana −%.2f)", k)
	}
	// #7351: the hit triggers an attack at a player would fire
	// (attack_hit_triggers.go).
	if k := p.hitForgone(st, atk); k > 0 {
		v -= k
		reason += fmt.Sprintf(" (its hit triggers −%.2f)", k)
	}
	return v, reason, true
}

// walkerLoyaltyValue is what removing power of w's left loyalty is
// worth: its share of the walker's value, all of it (and a commander's
// removal) at or above the loyalty left.
func (p *Policy) walkerLoyaltyValue(st *state, w *protocol.CardView, power, left int) float64 {
	share := 1.0
	if power < left {
		share = float64(power) / float64(left)
	}
	value := st.permanentValue(w)
	if share >= 1 {
		value = st.commanderRemovalValue(p.cfg, w, value)
	}
	return share * value * p.cfg.RemovalConfidence * st.leaderBoost(p.cfg, w.Controller)
}

// walkerBestBlock is what the defender's best single block of atk gains
// it, where v is the loyalty the block keeps: v, plus the attacker it
// kills less charge (what that death gives the bot back), less the
// blocker it loses. 0 when no block gains anything.
func (p *Policy) walkerBestBlock(st *state, atk *protocol.CardView, blockers []*protocol.CardView, v, charge float64) float64 {
	killed := max(st.w.CombatValue(atk), st.permanentValue(atk)) + p.commanderDeath(st, atk) + st.ownHeldValue(p.cfg, atk) - charge
	worst := 0.0
	// #10003 (attack_exchange_amps.go): who a block kills, with the damage
	// amplifiers on both creatures, read for each blocker's controller.
	amps := map[string]*exchangeAmps{}
	for _, b := range blockers {
		gain := v
		x, ok := amps[b.Controller]
		if !ok {
			x = p.attackExchangeAmps(st, b.Controller)
			amps[b.Controller] = x
		}
		ax, bx := x.pair(st, atk, b)
		blockerKills, attackerKills := st.soloExchange(ax, bx, p.cfg.AttackStrikeOrder)
		if blockerKills {
			gain += killed
		}
		if attackerKills {
			gain -= st.w.CombatValue(b)
		}
		worst = max(worst, gain)
	}
	return worst
}
