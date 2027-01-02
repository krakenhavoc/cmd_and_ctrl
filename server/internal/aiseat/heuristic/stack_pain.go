package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// stack_pain.go is #9987: the damage already on the stack at the bot,
// read by a cast whose mana hurts it (Config.CastPainReadsStack) and by a
// held shield before blockers (Config.ShieldReadsStackDamage).
//
// look24's seed 2424100 (curated table 2), turn 27, heuristic1's declare
// attackers step: the bot was on 4 life, seven creatures attacked it, and
// Aurelia, the Law Above's "3 damage to each opponent" was on the stack.
// It cast Utter End at Adeline (+11.20) through City of Brass, its only
// black source: the 1 life took it to 3 and the trigger took the rest.
// Teferi's Protection was ranked last, "a shield with nothing to save",
// because shieldSave reads combat damage only once blockers are declared.
//
//   - CastPainReadsStack: payMana pays the cast's cost from the bot's
//     untapped sources painless first, as the auto-tapper does; each
//     painful unit it must spend is a life (a painland's or Mana
//     Confluence's row, or a land whose tap trigger deals damage to the
//     bot, as City of Brass's does). When that life, with stackLossAtMe,
//     is all the bot's life, the cast is refused like any other suicide.
//     Which source the auto-tapper picks is its lane's; this only reads
//     what the bot's sources leave it.
//   - ShieldReadsStackDamage: a shield that declares `prevent` and
//     SurvivePhasesOut (Teferi's Protection: its controller's life can't
//     change, its permanents phase out) stops the stack's damage too.
//     Before blockers, with the stack's damage at the bot and every
//     attacker's combat damage at it lethal, it is worth shieldLethalSave
//     now. A fog that declares only `prevent` may be combat-only (Holy
//     Day; PreventsCombatDamageOnly is not on the wire), so it keeps
//     attack_shield_hold.go's reading.
//     #10231: a shield whose every prevention is of damage to the bot and
//     not of combat damage alone (Riot Control's "prevent all damage that
//     would be dealt to you this turn"; PreventsOnlyDamageToYou without
//     PreventsCombatDamageOnly, both on the wire now) stops the stack's
//     damage too. Short of lethal it is worth the life that damage takes
//     (lifeLossCost), so at 9 life under a Brash Taunter trigger dealing
//     8 it is cast. Teferi's Protection stays priced at lethal only.

// painUnits is the bot's untapped mana as payMana reads it, with every
// unit of a source that hurts the bot marked manaPain: a row with a life
// cost or "damage to you" (manaSourceOf), or a land with a triggered row
// that deals damage to the bot when tapped (painfulMana's reading). A
// source that needs mana in (a filter land) is left out.
func (st *state) painUnits(mm manaModel) []manaUnit {
	return st.painUnitsWithout(mm, "")
}

// painUnitsWithout is painUnits without the source skip, whose own cost
// taps it (#9987: an activation's).
func (st *state) painUnitsWithout(mm manaModel, skip string) []manaUnit {
	var out []manaUnit
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || c.Tapped || skip != "" && c.InstanceID == skip {
			continue
		}
		src, ok := manaSourceOf(c, mm)
		if !ok || src.input > 0 || (isCreature(c) && c.ActivationSick()) {
			continue
		}
		hurts := false
		for _, r := range c.AbilityRows {
			hurts = hurts || isLand(c) && r.Kind == "triggered" && strings.Contains(strings.ToLower(r.Label), "damage to you")
		}
		for _, u := range src.units {
			if hurts {
				u |= manaPain
			}
			out = append(out, u)
		}
	}
	return out
}

func painCount(units []manaUnit) int {
	n := 0
	for _, u := range units {
		if u&manaPain != 0 {
			n++
		}
	}
	return n
}

// castPainLoss is the life m's mana costs the bot: the painful units
// payMana must spend on its cost. Zero when the switch is off, when the
// cost can't be read, or when the bot's sources can't pay it.
func (p *Policy) castPainLoss(st *state, m legal.Move) int {
	if !p.cfg.CastPainReadsStack || m.Kind != legal.KindCast || st.view == nil || st.myEval == nil || st.myEval.CantLoseLife {
		return 0
	}
	cp := decode[castParams](m.Params)
	card := st.castCard(cp)
	if card == nil {
		return 0
	}
	cost, ok := st.planCastCost(m, card, cp)
	if !ok || cost.total() == 0 {
		return 0
	}
	units := st.painUnits(p.manaModel(st))
	before := painCount(units)
	if before == 0 {
		return 0
	}
	left, ok := payMana(units, cost, nil)
	if !ok {
		return 0
	}
	return before - painCount(left)
}

// chargeCastPainOnStack refuses m's cast when the life its mana costs,
// with the damage to the bot already on the stack, is all the bot's life.
func (p *Policy) chargeCastPainOnStack(st *state, m legal.Move, v float64, reason string) (float64, string) {
	n := p.castPainLoss(st, m)
	if n <= 0 {
		return v, reason
	}
	if n+st.stackLossAtMe() >= st.myEval.Life {
		return suicideValue, "cast declined: the life its mana costs, with the damage on the stack, takes the bot's last life"
	}
	return v, reason
}

// shieldStackLethal is what a shield that stops the damage to the bot on
// the stack saves before blockers: shieldLethalSave, less what shieldSave
// has already counted, when the stack's damage at the bot and the attack
// as declared kill it; otherwise (#10231) the life the stack's damage
// takes, on the life curve counter_life_loss.go prices a counter by
// (lifeLossCost). Zero when nothing on the stack damages the bot.
func (p *Policy) shieldStackLethal(st *state, pv *protocol.PurposeView, saved float64) (float64, string) {
	if !p.cfg.ShieldReadsStackDamage || !stopsStackDamage(pv, p.shieldPricesStackLife(), p.cfg.FogReadsStackDamage) ||
		saved >= shieldLethalSave || st.myEval == nil || st.myEval.CantLoseLife {
		return 0, ""
	}
	loss := st.stackLossAtMe()
	// #10408 (drain_loop_shield.go): with its life locked, the rest of a
	// drain loop firing now too.
	ahead := 0
	if pv.SurvivePhasesOut {
		ahead = p.drainLoopAhead(st)
	}
	if loss+ahead <= 0 {
		return 0, ""
	}
	dmg := 0
	if !st.myTurn {
		twice := st.damageToMeFactor()
		for i := range st.view.Battlefield.Cards {
			a := &st.view.Battlefield.Cards[i]
			if st.atUs(a.AttackingTarget) {
				dmg += max(combatDamage(a), 0) * twice
			}
		}
	}
	if loss+ahead+dmg < st.myEval.Life {
		if loss <= 0 {
			return 0, ""
		}
		if !pv.PreventsOnlyDamageToYou || !p.shieldPricesStackLife() {
			// Teferi's Protection keeps its lethal reading: spent on a
			// few life, it is not there for the wipe.
			return 0, ""
		}
		return st.w.lifeLossCost(st.myEval.Life, float64(loss)), ", shield: prevents the damage on the stack"
	}
	if ahead > 0 && loss+dmg < st.myEval.Life {
		return shieldLethalSave - saved, ", shield: the drain loop firing now kills me"
	}
	return shieldLethalSave - saved, ", shield: the damage on the stack and the attack kill me"
}

// shieldPricesStackLife is #10231's reading: a shield of damage to the
// bot alone stops the stack's damage, and short of lethal is worth the
// life it saves (Config.ShieldPricesStackLife, under
// ShieldReadsStackDamage).
func (p *Policy) shieldPricesStackLife() bool {
	return p.cfg.ShieldReadsStackDamage && p.cfg.ShieldPricesStackLife
}

// stopsStackDamage reports whether a shield's `prevent` stops damage on
// the stack aimed at its controller: Teferi's Protection
// (SurvivePhasesOut: its controller's life can't change), with allFog a
// fog spell of every source's damage to its controller (allDamageFog), or, with
// #10231's reading (youOnly), a prevention of damage to its controller
// alone that is not of combat damage alone (Riot Control; not Holy Day).
// The scope is the one smart auto-pass matches `prevent` by
// (internal/legal, you_prevent.go).
func stopsStackDamage(pv *protocol.PurposeView, youOnly, allFog bool) bool {
	if pv == nil || !pv.Declares("prevent") {
		return false
	}
	if pv.SurvivePhasesOut {
		return true
	}
	if allFog && allDamageFog(pv) {
		// #9987 (Config.FogReadsStackDamage): Comeuppance, Channel Harm.
		return true
	}
	// Ultimate Magic: Holy prevents only when cast from exile; its
	// `survive` is the part that always holds, so it isn't read here.
	return youOnly && pv.PreventsOnlyDamageToYou && !pv.PreventsCombatDamageOnly && !pv.Declares("survive")
}

// allDamageFog reports whether a spell's `prevent` is a fog of all the
// damage sources other than its controller would deal to it this turn,
// not of combat damage alone (#9987): Comeuppance's and Channel Harm's
// "prevent all damage that would be dealt to you and permanents you
// control this turn by sources you don't control". It declares
// ShieldsController (#7169: it keeps combat damage from killing its
// controller) without PreventsCombatDamageOnly. A fog that is also a
// combat trick (`combat_grant`: Take the Bait, Illusionist's Gambit) or
// a body (`makes_blocker`: Herald of Eternal Dawn, Selfless Squire) is
// left to the readings above: the trick's prevention is bound to the
// combat, and a body's is read by its own rules. So is one that also
// declares `survive` (Ultimate Magic: Holy).
//
// Its prevention also covers the bot's permanents, so unlike Riot Control
// it keeps Teferi's Protection's lethal-only reading (shieldStackLethal):
// it is worth the game when the stack's damage and the attack kill the
// bot, and nothing for a few life.
func allDamageFog(pv *protocol.PurposeView) bool {
	return pv.ShieldsController && !pv.PreventsCombatDamageOnly &&
		!pv.Declares("combat_grant") && !pv.Declares("makes_blocker") && !pv.Declares("survive")
}
