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

// isFogShield reports whether card is #7169's Fog with more on it: a
// spell that declares `prevent` and ShieldsController, whatever else it
// declares (Take the Bait's combat grant, Druid's Deliverance's token,
// Comeuppance's damage). Only its prevention is priced as a shield.
func isFogShield(card *protocol.CardView) bool {
	return card != nil && !isPermanentSpell(card) && card.Purpose != nil &&
		card.Purpose.ShieldsController && card.Purpose.Declares("prevent")
}

// isShield is isShieldSpell, widened by Config.PriceFogExtras to a Fog
// with more on it (isFogShield). extra says the card is a shield only
// that way.
func (p *Policy) isShield(card *protocol.CardView, cp castParams) (ok, extra bool) {
	if isShieldSpell(card, cp) {
		return true, false
	}
	if p.cfg.PriceFogExtras && isFogShield(card) {
		return true, true
	}
	return false, false
}

// shieldSave is what a shield spell saves in this window (#6596), and
// why. Zero when it saves nothing here.
func (p *Policy) shieldSave(st *state, card *protocol.CardView, cp castParams) (float64, string) {
	ok, extra := p.isShield(card, cp)
	if !p.cfg.PriceShieldSaves || !ok || st.shieldOnStack(p) {
		return 0, ""
	}
	pv := card.Purpose
	survive, protect := pv.Declares("survive"), pv.Declares("protect")
	if extra {
		// Only the Fog's prevention shields the bot's side.
		survive, protect = false, false
	}
	if survive && pv.SurviveNeedsGift && cp.GiftOpponent == "" && p.cfg.SurviveSavesByThreat {
		// #6789: Dawn's Truce's indestructible comes with its gift only.
		survive = false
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
			saved += t.chance * st.permanentValue(c)
		}
		if saved > 0 {
			why = ", shield: saves my permanents from the stack"
		}
	}
	if pv.Declares("prevent") {
		if v, lethal := st.combatDamageSave(); v > 0 && (lethal || !extra) {
			// A Fog with more on it is a shield against lethal damage
			// only (#7169): short of that, what else it does is
			// priced as it was, and the card is kept for the hit that
			// kills.
			saved += v
			if lethal {
				why += ", shield: prevents lethal combat damage"
			} else {
				why += ", shield: prevents combat damage"
			}
		}
	}
	return saved, why
}

// shieldOnStack reports whether the bot already has a shield spell on the
// stack.
func (st *state) shieldOnStack(p *Policy) bool {
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller != st.me || it.Kind != "spell" {
			continue
		}
		if c := st.stack[it.SourceCardID]; c != nil {
			if ok, _ := p.isShield(c, castParams{}); ok {
				return true
			}
		}
	}
	return false
}

// combatDamageSave is what preventing the combat damage coming at the bot
// this turn is worth, once blockers are declared: shieldLethalSave when
// it would kill the bot (its life, or one commander's damage), else the
// life at Weights.Life a point. lethal says which.
func (st *state) combatDamageSave() (float64, bool) {
	if st.myTurn || st.step != "declare_blockers" || st.myEval == nil {
		return 0, false
	}
	cmdrLethal := 21
	if s := st.view.Settings; s != nil && s.CommanderDamage > 0 {
		cmdrLethal = s.CommanderDamage
	}
	dmg := 0
	lethal := false
	for i := range st.view.Battlefield.Cards {
		a := &st.view.Battlefield.Cards[i]
		if a.AttackingTarget != st.me {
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
	if lethal {
		return shieldLethalSave, true
	}
	return st.w.Life * float64(dmg), false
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
// one whose alternative cost spends other cards. A Fog with more on it
// (Config.PriceFogExtras) that saves nothing keeps its own price too: what
// else it does may be worth the cast.
func (p *Policy) shieldCastValue(st *state, card *protocol.CardView, cp castParams) (float64, string, bool) {
	ok, extra := p.isShield(card, cp)
	if !p.cfg.PriceShieldSaves || !ok || card.Modes != nil || len(cp.AltCostIDs) > 0 {
		return 0, "", false
	}
	saved, why := p.shieldSave(st, card, cp)
	if saved <= 0 && extra {
		return 0, "", false
	}
	if saved <= 0 {
		return shieldIdle, "cast declined: a shield with nothing to save (#6596)", true
	}
	if cp.FromZone == "" || cp.FromZone == "hand" || cp.FromZone == "command" {
		saved -= st.w.Hand
	}
	return saved, "cast shield" + why, true
}

// isShieldCard is isShield's first answer.
func (p *Policy) isShieldCard(card *protocol.CardView, cp castParams) bool {
	ok, _ := p.isShield(card, cp)
	return ok
}
