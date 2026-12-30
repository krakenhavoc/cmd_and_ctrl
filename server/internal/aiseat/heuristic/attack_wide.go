package heuristic

import (
	"fmt"
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_wide.go: a swing of more attackers than the defender has
// blockers (Config.AttackWide, #6640).
//
// decideAttack prices one attacker at a time, and the first attacker at
// a seat is priced as if the defender blocked it: with nothing declared
// yet, every blocker is free. So a board of 1/1 tokens never sent the
// first one. Four Goblins, a Beetleback Chief and a Kessig Flamebreather
// sat home against a 34-life seat with one untapped 2/4, because each
// Goblin alone dies to the block. The defender can block only as many
// attackers as it has creatures (CR 509.1a), and the rest connect. The
// all-in kill (lethalPush) already counts that overflow, but only when
// it kills; the two-turn race and attrition plans only when they end the
// game soon.
//
// So, in a window where the creature-at-a-time price finds no attack
// worth making, the bot weighs a whole swing at each seat. The defender
// answers it the way decideBlock would: each blocker goes in front of
// the attacker where it gains most (the attacker it kills, less itself
// if it dies, plus the damage it stops on the life curve), while that
// gain is positive. The swing is worth what connects, through the threat
// scale as any attack damage is, less what the blocks kill, plus the
// blockers that die, less what sending the whole swing costs the bot's
// defence until it untaps (the crack-back AttackKeepsBlockers prices,
// counted for the swing at once). The members start as every creature
// that can attack the seat, and the one whose removal raises the value
// most is dropped until none does. A swing of two or more worth more
// than PassThreshold is sent like a race plan, one declaration per
// window, at the seat where it is worth most. A swing under way is
// finished before anything else is declared.

// widePlan is the swing planWide chose: the seat, the members to
// declare (already-declared ones included) and what it is worth.
type widePlan struct {
	target  string
	members []*protocol.CardView
	value   float64
	through int
}

// planWide finds the best swing at any seat, or nil. Only seats where
// some attacker is already declared are considered when `continuing`.
func (p *Policy) planWide(st *state, moves []legal.Move, continuing bool) *widePlan {
	if !p.cfg.AttackWide {
		return nil
	}
	// #7611: an attacker with a seat nothing can block it at does not join
	// a swing at one that can (blockedWhileOpen, #6609). A swing already
	// under way is still finished.
	var open map[string]bool
	leader := ""
	if p.cfg.WideKeepsOpenSeats && !continuing {
		open, leader = p.openSeats(st, moves), p.runawayLeader(st, moves)
	}
	cands := map[string][]*protocol.CardView{}
	seen := map[string]bool{}
	for i := range moves {
		if !plainAttack(moves[i]) {
			continue
		}
		ap := decode[attackParams](moves[i].Params)
		atk := st.bf[ap.Attacker]
		if atk == nil || st.evals[ap.Target] == nil || combatPower(atk) <= 0 || seen[ap.Attacker+ap.Target] {
			continue
		}
		if ap.Target != leader && blockedWhileOpen(st, open, atk, ap.Target) {
			continue
		}
		seen[ap.Attacker+ap.Target] = true
		cands[ap.Target] = append(cands[ap.Target], atk)
	}
	var best *widePlan
	for _, def := range st.opps {
		if def == nil || def.Eliminated || def.Life <= 0 || def.CantLoseLife {
			continue
		}
		// #9967: none of the swing's damage lands into a seen fog
		// (seen_fog_attack.go).
		if p.foggedAttack(st, def.ID) {
			continue
		}
		var fixed []*protocol.CardView
		for i := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[i]
			if c.Controller == st.me && c.AttackingTarget == def.ID {
				fixed = append(fixed, c)
			}
		}
		if continuing && len(fixed) == 0 {
			continue
		}
		free := cands[def.ID]
		if len(free) == 0 {
			continue
		}
		plan := p.bestWideSwing(st, def, fixed, free)
		if plan != nil && (best == nil || plan.value > best.value) {
			best = plan
		}
	}
	return best
}

// bestWideSwing drops members of the whole swing at def while dropping
// one raises its value, and returns it when it is worth sending.
func (p *Policy) bestWideSwing(st *state, def *SeatEval, fixed, free []*protocol.CardView) *widePlan {
	members := slices.Clone(free)
	value, through := p.wideValue(st, def, fixed, members)
	for len(members) > 0 {
		drop, dropVal, dropThrough := -1, value, through
		for i := range members {
			rest := slices.Delete(slices.Clone(members), i, i+1)
			if v, t := p.wideValue(st, def, fixed, rest); v > dropVal {
				drop, dropVal, dropThrough = i, v, t
			}
		}
		if drop < 0 {
			break
		}
		members = slices.Delete(members, drop, drop+1)
		value, through = dropVal, dropThrough
	}
	if len(fixed)+len(members) < 2 || len(members) == 0 || value <= p.cfg.PassThreshold {
		return nil
	}
	return &widePlan{target: def.ID, members: append(slices.Clone(fixed), members...), value: value, through: through}
}

// wideValue is wideValueNow, read under Config.AttackPlansReadSeenRemoval
// (#9967, seen_attack.go) without the attackers def's seen removal takes:
// they connect for nothing and are not home either.
func (p *Policy) wideValue(st *state, def *SeatEval, fixed, members []*protocol.CardView) (float64, int) {
	if p.cfg.AttackPlansReadSeenRemoval && !st.laterTurn {
		rs, rf, rest, left := st.raceWithoutSeenRemoval(def.ID, fixed, slices.Concat(fixed, members))
		if !left {
			return 0, 0
		}
		if rs != st {
			return p.wideValueNow(rs, def, rf, rest[len(rf):])
		}
	}
	return p.wideValueNow(st, def, fixed, members)
}

// wideValueNow prices sending fixed+members at def: damage that connects,
// less the blocks' kills, plus the blockers that die, less the defence
// the undeclared members take away.
func (p *Policy) wideValueNow(st *state, def *SeatEval, fixed, members []*protocol.CardView) (float64, int) {
	unpumped := append(slices.Clone(fixed), members...)
	if len(unpumped) == 0 {
		return 0, 0
	}
	// #7638 (attack_own_pump.go): as the swing's own pumps leave it. What
	// a member is worth when it dies, and the kill check, which adds the
	// pumps itself, read it unpumped.
	swing := p.ownPumpedSwing(st, unpumped)
	// #7499 (attack_sweep.go): less what the swing's attack triggers kill.
	blockers, swept := p.ownSweep(st, def.ID, fixed, members)
	used := make([]bool, len(blockers))
	blocked := make([]bool, len(swing))
	v := swept
	// One block's gain to the defender reads only its two creatures, so
	// each is priced once and not again for every block chosen (#7962).
	type wideBlock struct {
		ok, blockerKills, attackerKills bool
		gain                            float64
	}
	blocks := make([]wideBlock, 0, len(blockers)*len(swing))
	// #10297 (equip_dry_run_cap.go): one swing priced counts on a dry run's
	// meter, at its blockers times its attackers.
	st.crackMemory.tick(swing, blockers)
	for _, b := range blockers {
		for j, a := range swing {
			var w wideBlock
			if !hasKeyword(a, "menace") && couldBlock(st, def.ID, a, b) {
				w.ok = true
				w.blockerKills, w.attackerKills = st.soloExchange(a, b, p.cfg.AttackStrikeOrder)
				w.gain = float64(combatPower(a)) * st.w.MarginalLife(def.Life)
				if w.blockerKills {
					w.gain += p.wideLoss(st, unpumped[j])
				}
				if w.attackerKills {
					w.gain -= p.tradedBlockerLoss(st, b, st.w.CombatValue(b))
				}
			}
			blocks = append(blocks, w)
		}
	}
	// The one-to-one blocks, each blocker in front of the attacker where
	// it gains most, then the gangs that kill what no one blocker can
	// (attack_wide_gang.go). With WideGangBeforeBlocks (#8497) the gangs
	// may also go first, and the defender keeps whichever answer gains
	// it more (attack_wide_regang.go).
	oneToOne := func(used, blocked []bool) float64 {
		dv := 0.0
		for {
			bi, ai, gain := -1, -1, 0.0
			var bk, ak bool
			for i := range blockers {
				if used[i] {
					continue
				}
				for j := range swing {
					w := blocks[i*len(swing)+j]
					if w.ok && !blocked[j] && w.gain > gain {
						bi, ai, gain, bk, ak = i, j, w.gain, w.blockerKills, w.attackerKills
					}
				}
			}
			if bi < 0 {
				return dv
			}
			used[bi], blocked[ai] = true, true
			if bk {
				dv -= p.wideLoss(st, unpumped[ai])
			}
			if ak {
				dv += p.tradedBlockerLoss(st, blockers[bi], st.w.CombatValue(blockers[bi]))
			}
		}
	}
	bv := oneToOne(used, blocked)
	bv += p.wideGangs(st, def, swing, unpumped, blockers, used, blocked, false)
	if p.cfg.WideGangBeforeBlocks {
		bv, blocked = p.wideGangFirst(st, def, swing, unpumped, blockers, bv, blocked, oneToOne)
		// bot326 (attack_wide_commander_gang.go): and a gang that kills
		// the bot's commander for cheap blockers.
		bv, blocked = p.wideCommanderGangFirst(st, def, swing, unpumped, blockers, bv, blocked, oneToOne)
	}
	v += bv
	through := 0
	for j, a := range swing {
		if !blocked[j] {
			through += combatPower(a)
		}
	}
	// A defender the profitable blocks would leave dead blocks to live
	// instead: the damage that connects is then what no set of blocks
	// can stop (lethalCombat), and only that is a kill.
	lethal := false
	// #6868 (attack_ping_price.go): each new attacker's ping lands
	// whatever blocks.
	pingV, pings := p.pingPrice(st, def, members)
	if through+pings >= def.Life {
		least := lethalCombat(st, def.ID, unpumped, blockers)
		lethal = least >= def.Life
		through = min(through, least)
	}
	dmg := float64(through) * p.cfg.DamageToOpponent
	if p.cfg.ThreatWeightedAttacks {
		dmg *= st.threatDamageScale(def.ID)
	}
	v += dmg + pingV
	if !lethal {
		// #8267 (crown_wide.go): and the crown the damage takes.
		v += p.wideCrownValue(st, def, through)
	}
	if lethal {
		v += p.cfg.LethalBonus
	} else {
		// #8101 (attack_tax_held.go): the held removal the members' taxes
		// strand.
		v -= p.swingTaxHeldCost(st, def.ID, len(members))
	}
	// #7191: and the casts the members' mana pays for (attack_cast_mana.go).
	// #8502: and the attack-count triggers its size sets off
	// (attack_wide_punisher.go).
	v -= p.widePunishCost(st, len(members))
	return v - p.swingHomeCost(st, members) - p.castManaCost(st, members), through
}

// wideLoss is what losing attacker a in a block costs the bot, as
// attackValue prices it.
func (p *Policy) wideLoss(st *state, a *protocol.CardView) float64 {
	if p.cfg.AttackKeepsBlockers {
		return max(st.w.CombatValue(a), st.permanentValue(a)) + p.commanderDeath(st, a)
	}
	return st.w.CombatValue(a) + p.commanderDeath(st, a)
}

// swingHomeCost is what sending every member at once costs the bot's
// defence until its next untap: the crack-back's cost with them all
// tapped less its cost with them home (keepValue, for a set). Vigilant
// members stay home.
func (p *Policy) swingHomeCost(st *state, members []*protocol.CardView) float64 {
	if !p.cfg.AttackKeepsBlockers || len(st.opps) == 0 || len(members) == 0 {
		return 0
	}
	home := homeBlockers(st)
	var without, left []*protocol.CardView
	for _, c := range home {
		gone := false
		for _, m := range members {
			if m.InstanceID == c.InstanceID && !hasKeyword(m, "vigilance") {
				gone = true
				break
			}
		}
		if gone {
			left = append(left, c)
		} else {
			without = append(without, c)
		}
	}
	if len(without) == len(home) || p.doomedAtHome(st) {
		// #7640 (home_worth.go): nobody leaves, or nobody at home helps.
		return 0
	}
	if p.cfg.CrackBackFocus {
		// #8135 (crack_focus.go).
		return max(p.crackFocusDelta(st, without, st, home), p.homeJobs(st, home, without, left))
	}
	eqIn, killIn := p.crackBackThreat(st, home)
	eqOut, killOut := p.crackBackThreat(st, without)
	killIn += p.answeredKillers(st, home) // #6791
	killOut += p.answeredKillers(st, without)
	// #7644: or the other jobs they do untapped (attack_home_jobs.go).
	return max(p.crackCost(st, eqOut, killOut)-p.crackCost(st, eqIn, killIn), p.homeJobs(st, home, without, left))
}

// wideAttack declares the plan's next member at its seat.
func (p *Policy) wideAttack(st *state, moves []legal.Move, plan *widePlan) (int, string, bool) {
	rp := &racePlan{target: plan.target, swing: plan.members}
	rp.reason = fmt.Sprintf(wideReasonPrefix+"%d at a seat with fewer blockers, %d through (+%.2f)",
		len(plan.members), plan.through, plan.value)
	d, ok := p.raceAttack(st, moves, rp)
	return d.Index, d.Reason, ok
}
