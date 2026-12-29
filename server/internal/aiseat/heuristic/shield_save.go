package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// shield_save.go is #6596's Config.PriceShieldSaves: a spell that shields
// the bot's whole side, such as Teferi's Protection, priced by what it
// saves when it is cast.
//
// Such a spell names no target and declares only what it answers
// (`survive`, `protect`, `prevent`), so the heuristic priced it by its
// mana value, under InstantThreshold, in every window. In 30 games
// Teferi's Protection was offered 31 times and never cast, not even with
// a wipe on the stack. answers.go prices an activated row on one
// creature by what it saves (ADR 0142 decision 6); this is the same price
// for a spell over the bot's side:
//
//   - A WIPE OR REMOVAL ON THE STACK. Each of the bot's creatures that an
//     opponent's item would remove (state.threatsTo: a targeted item at
//     RemovalConfidence, a declared sweep at its share) is worth its value
//     times that chance. `survive` saves it from anything; `protect` only
//     from what targets it. Only creatures: a shield declares no scope,
//     and Flawless Maneuver's indestructible is for creatures alone (it
//     was cast against an ability that destroys an artifact).
//     With Config.ShieldSkipsExile (#8046) a shield that declares
//     `survive` and not `protect` saves nothing from a threat that
//     exiles, bounces or shrinks (threats.beyondDestroy): a free
//     Flawless Maneuver was cast under Utter End and Path to Exile.
//     With Config.ShieldSweepSkipsHexproof (#8453) a shield that declares
//     both saves nothing from a sweep that exiles, bounces or shrinks
//     (threats.sweepBeyondDestroy) unless it declares SurvivePhasesOut:
//     Dawn's Truce was cast under Toxic Deluge.
//     With Config.PhaseShieldKeepsKill (#8672) a shield that phases out
//     saves nothing in the bot's own combat while its attack still kills
//     without what the stack threatens: phasing ends the attack.
//   - COMBAT DAMAGE AT THE BOT. After blockers are declared, a spell that
//     declares `prevent` prevents the combat damage the unblocked
//     attackers would deal the bot. When that damage, or one commander's,
//     is lethal, the save is the game (shieldLethalSave); otherwise it is
//     the life, at Weights.Life a point.
//
// A shield already on the stack from the bot saves the same things, so a
// second one is priced at nothing.

// shieldLethalSave is what a spell that stops the bot losing the game
// this turn saves: more than any development it could make instead.
const shieldLethalSave = 20.0

// blockerShieldSpell reports whether card is a Fog that makes blockers
// (#6770): no permanent, no target, and declared answers that are
// `prevent` and `makes_blocker` and nothing else (Arachnogenesis,
// Druid's Deliverance, Inkshield, Galadhrim Ambush). Its tokens come with
// the prevention, so as a shield it is priced at no more than it saves:
// the blockers are left out of its price, never charged. Without it the
// blocker answer failed defensiveAnswerOnly, so Arachnogenesis was no
// hold card: at 2 life, facing a board that kills it through two attack
// taxes, the bot tapped its mana for Temple Bell
// (judged-caadad97-3019-s3).
func blockerShieldSpell(card *protocol.CardView, cp castParams) bool {
	if card == nil || isPermanentSpell(card) || len(spellTargets(card, cp)) > 0 {
		return false
	}
	pv := card.Purpose
	if pv == nil || pv.Priced() || pv.Answers == nil || !pv.Declares("prevent") {
		return false
	}
	for _, a := range *pv.Answers {
		if a != "prevent" && a != "makes_blocker" {
			return false
		}
	}
	return true
}

// isShieldSpell reports whether card is a spell that shields its
// controller's side: no permanent, no target, and a purpose that declares
// only defensive answers, at least one of them `survive`, `protect` or
// `prevent`.
func isShieldSpell(card *protocol.CardView, cp castParams) bool {
	if card == nil || isPermanentSpell(card) || len(spellTargets(card, cp)) > 0 {
		return false
	}
	pv := card.Purpose
	if !defensiveAnswerOnly(pv) {
		return false
	}
	return pv.Declares("survive") || pv.Declares("protect") || pv.Declares("prevent")
}

// fullShieldSpell reports whether card is a spell that keeps combat
// damage from killing its controller and declares something beside its
// defensive answers (#7169): no permanent, no target, `prevent` and
// Purpose.ShieldsController. Take the Bait also declares `combat_grant`,
// Druid's Deliverance `makes_blocker`, Peel Out a token, so
// defensiveAnswerOnly turns them away from isShieldSpell.
func fullShieldSpell(card *protocol.CardView, cp castParams) bool {
	if card == nil || isPermanentSpell(card) || len(spellTargets(card, cp)) > 0 {
		return false
	}
	pv := card.Purpose
	return pv != nil && pv.ShieldsController && pv.Declares("prevent")
}

// shieldSpell is isShieldSpell, with Config.ShieldsWithExtras a
// fullShieldSpell too, and with Config.ShieldsMakeBlockers a
// blockerShieldSpell too.
func (p *Policy) shieldSpell(card *protocol.CardView, cp castParams) bool {
	return isShieldSpell(card, cp) ||
		(p.cfg.ShieldsWithExtras && fullShieldSpell(card, cp)) ||
		(p.cfg.ShieldsMakeBlockers && blockerShieldSpell(card, cp)) ||
		(p.cfg.ShieldsTakeTeamTricks && teamTrickShield(card, cp))
}

// shieldSave is what a shield spell saves in this window (#6596), and
// why. Zero when it saves nothing here.
func (p *Policy) shieldSave(st *state, card *protocol.CardView, cp castParams) (float64, string) {
	if !p.cfg.PriceShieldSaves || !p.shieldSpell(card, cp) || p.shieldOnStack(st) {
		return 0, ""
	}
	pv := card.Purpose
	survive, protect := pv.Declares("survive"), pv.Declares("protect")
	if survive && pv.SurviveNeedsGift && cp.GiftOpponent == "" && p.cfg.SurviveSavesByThreat {
		// #6789: Dawn's Truce's indestructible comes with its gift only.
		survive = false
	}
	if p.phaseShieldForfeitsKill(st, pv) {
		// #8672 (phase_shield_attack.go).
		return 0, ""
	}
	var saved float64
	why := ""
	if (survive || protect) && len(st.view.StackItems) > 0 {
		for i := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[i]
			if c.Controller != st.me || !isCreature(c) {
				continue
			}
			t, ok := st.threatsTo(c, p.cfg.RemovalConfidence)
			if !ok || (!survive && t.sweep) {
				continue
			}
			if p.cfg.ShieldSkipsExile && !protect && t.beyondDestroy {
				// #8046: indestructible doesn't stop an exile, a bounce
				// or −N/−N.
				continue
			}
			if p.cfg.ShieldSweepSkipsHexproof && protect && t.sweepBeyondDestroy && !pv.SurvivePhasesOut {
				// #8453: hexproof doesn't stop a sweep, and the survive
				// beside it (indestructible) doesn't stop one that
				// exiles, bounces or shrinks. Phasing does.
				continue
			}
			saved += t.chance * st.permanentValue(c)
		}
		if saved > 0 {
			why = ", shield: saves my permanents from the stack"
		}
	}
	if survive && !pv.Declares("prevent") {
		// #8204 (shield_combat_deaths.go).
		if v := p.shieldCombatDeaths(st); v > 0 {
			saved += v
			why += ", shield: saves my creatures from combat damage"
		}
	}
	if pv.Declares("prevent") {
		if v, lethal := st.combatDamageSave(); v > 0 {
			saved += v
			if lethal {
				why += ", shield: prevents lethal combat damage"
			} else if dmg, _ := st.combatDamageComing(); p.halfLifeFog(card, cp) && st.costsHalfLife(dmg) {
				// #6770 (half_life_fog.go).
				saved += max(halfLifeSave-v, 0)
				why += ", shield: prevents damage worth half my life"
			} else {
				why += ", shield: prevents combat damage"
			}
		}
	}
	// #9987 (stack_pain.go): before blockers, the stack's damage and the
	// attack as declared.
	if sv, w := p.shieldStackLethal(st, pv, saved); sv > 0 {
		saved += sv
		why += w
	}
	return saved, why
}

// shieldOnStack reports whether the bot already has a shield spell on the
// stack.
func (p *Policy) shieldOnStack(st *state) bool {
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller != st.me || it.Kind != "spell" {
			continue
		}
		if c := st.stack[it.SourceCardID]; c != nil && p.shieldSpell(c, castParams{}) {
			return true
		}
	}
	return false
}

// combatDamageSave is what preventing the combat damage coming at the bot
// this turn is worth, once blockers are declared: shieldLethalSave when
// it would kill the bot (its life, or one commander's damage), else the
// life at Weights.Life a point. lethal says which.
func (st *state) combatDamageSave() (float64, bool) {
	dmg, lethal := st.combatDamageComing()
	switch {
	case dmg <= 0:
		return 0, false
	case lethal:
		return shieldLethalSave, true
	}
	return st.w.Life * float64(dmg), false
}

// combatDamageComing is the combat damage that reaches the bot this turn
// on an opponent's turn once blockers are declared, and whether it, or one
// commander's part of it, kills the bot.
func (st *state) combatDamageComing() (int, bool) {
	if st.myTurn || st.step != "declare_blockers" || st.myEval == nil {
		return 0, false
	}
	cmdrLethal := 21
	if s := st.view.Settings; s != nil && s.CommanderDamage > 0 {
		cmdrLethal = s.CommanderDamage
	}
	dmg := 0
	lethal := false
	// #8217 (damage_doubler.go): a Sawhorn Nemesis that chose the bot.
	twice := st.damageToMeFactor()
	for i := range st.view.Battlefield.Cards {
		a := &st.view.Battlefield.Cards[i]
		// #8380 (combat_removal_pending.go): not one the bot's own
		// Labyrinth is taking out of combat.
		if !st.atUs(a.AttackingTarget) || st.leavesCombat(a.InstanceID) {
			continue
		}
		through := combatDamage(a)
		if blockers := blockersOn(st, a.InstanceID); len(blockers) > 0 {
			if !hasKeyword(a, "trample") {
				continue
			}
			for _, b := range blockers {
				through -= max(b.Toughness, 0)
			}
		}
		if through <= 0 {
			continue
		}
		through *= twice
		dmg += through
		if a.IsCommander && st.seat != nil && st.seat.CommanderDamage[a.InstanceID]+through >= cmdrLethal {
			lethal = true
		}
	}
	if dmg <= 0 {
		return 0, false
	}
	if !st.myEval.CantLoseLife && dmg >= st.myEval.Life {
		lethal = true
	}
	return dmg, lethal
}

// shieldIdle is a shield spell's price when it saves nothing: below
// passing, so the bot keeps it for the window it is printed for, as
// answers.go's valueInResponse keeps a defensive row.
const shieldIdle = -0.5

// shieldCastValue is the price of a shield spell's cast: what it saves,
// less the card when it comes from hand, or shieldIdle when it saves
// nothing, whatever it costs (Flawless Maneuver is free with a commander
// out, and was cast in the bot's own main phase for nothing). ok is false
// for any other cast, which keeps its price, and for a modal shield or
// one whose alternative cost spends other cards.
func (p *Policy) shieldCastValue(st *state, card *protocol.CardView, cp castParams) (float64, string, bool) {
	if !p.cfg.PriceShieldSaves || !p.shieldSpell(card, cp) || card.Modes != nil || len(cp.AltCostIDs) > 0 {
		return 0, "", false
	}
	saved, why := p.shieldSave(st, card, cp)
	if saved <= 0 {
		return shieldIdle, "cast declined: a shield with nothing to save (#6596)", true
	}
	if cp.FromZone == "" || cp.FromZone == "hand" || cp.FromZone == "command" {
		// #9908 (shield_option.go): or what it would save from a sweep.
		if opt := p.shieldOption(st, card, saved); opt > st.w.Hand {
			if saved <= opt {
				return saved - opt, "cast declined: the shield is kept for a sweep (#9908)", true
			}
			return saved - opt, "cast shield" + why + ", over what it would save from a sweep (#9908)", true
		}
		saved -= st.w.Hand
	}
	return saved, "cast shield" + why, true
}
