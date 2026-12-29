package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// shield_commander.go is #7626's Config.ShieldCommanderAfterCombat: once
// the bot's combat is over, an Equipment that only shields and hastes
// (Lightning Greaves, Swiftfoot Boots) is worth the shield it gives through
// the opponents' turns, and that is worth most on the commander.
//
// equip_move.go lets an Equipment move between the bot's own creatures only
// onto the better body, so in judged-db6f0673-1842-s0 the Greaves stayed on
// a Birds of Paradise that had attacked, in the second main phase, with the
// commander unprotected beside it and an equip cost of {0}. A commander
// removed costs {2} more to cast again (CR 903.8), which attach_host.go
// already prices for a first equip (attachCommanderProtectShare).
//
// With the switch on, a move in the bot's second main phase between its
// commander and another of its creatures, either way, is judged by that
// shield alone: attachCommanderProtectShare of the commander's worth against
// attachProtectShare of the other's, less the equip's mana at
// AttackTaxPenalty. Each worth is the creature's without the keywords the
// Equipment grants, untapped and not summoning-sick, so it does not depend
// on which of them wears the Equipment: a move that pays can't pay back,
// and the Equipment comes to rest (equip_move.go's guarantee, #2449).
//
// With Config.ShieldHostsLastTheTurn (#9295, bot258) neither phase moves the
// Equipment off a creature that keeps it onto one that is a creature this
// turn only: in seed 25800016 turns 7 and 8, after combat, Swiftfoot Boots
// went from Bello, Bard of the Brambles to the Alchemist's Talent Bello
// animates, for {1} each time. They fell off as the turn ended and Bello
// spent the opponents' turns without hexproof. equip_move.go's
// AttachHostsLastTheTurn refuses that move, but this rule judged it first.
//
// The first main phase, a first equip, a move between two creatures that are
// not the commander, and an Equipment that grants anything else keep their
// rules.
//
// judged115 (#9259, Config.ShieldCommanderBeforeCombat): the first main
// phase is judged the same way for a move off the commander when the haste
// the Equipment grants buys neither creature an attack: the new host can
// attack without it and the commander did not enter this turn. In seed
// 11500101 the move rule's body comparison took Lightning Greaves off
// Aurelia, the Law Above before each combat onto the Phyrexian Germ under
// Kaldra Compleat, which has haste and indestructible of its own, and this
// rule put them back after it:
// two equips a turn, and the commander without shroud through her own
// combat. A move onto a creature that needs the haste is still
// haste_equip_move.go's. With the switch on, in both main phases, each
// creature's worth leaves out what its Equipment grants it, since the
// Equipment stays on the battlefield when its host is removed: the Germ
// is worth its own 0/0 body, not Kaldra's 5/5 with four keywords.

// shieldAfterCombat judges an equip that moves src to or from the bot's
// commander after its combat. ruled is true when this rule, not idleEquip,
// judges the move; pays is then whether the shield is worth more on the new
// host, net of the mana.
func (p *Policy) shieldAfterCombat(st *state, src *protocol.CardView, cp activateParams, mana int) (pays, ruled bool) {
	if src == nil || src.Controller != st.me || !st.myTurn {
		return false, false
	}
	before := false
	switch st.step {
	case "postcombat_main":
		if !p.cfg.ShieldCommanderAfterCombat {
			return false, false
		}
	case "precombat_main", "begin_combat":
		if !p.cfg.ShieldCommanderBeforeCombat {
			return false, false
		}
		before = true
	default:
		return false, false
	}
	row := rowAt(src, cp.AbilityIndex)
	if row == nil || !row.Equip {
		return false, false
	}
	host, target := st.attach.hostOf(src), equipTarget(st, cp)
	if host == nil || target == nil || host.InstanceID == target.InstanceID ||
		host.Controller != st.me || target.Controller != st.me || !isCreature(host) || !isCreature(target) {
		return false, false
	}
	mine := func(c *protocol.CardView) bool { return c.IsCommander && c.Owner == st.me }
	if mine(host) == mine(target) {
		return false, false
	}
	// Before combat, only a move off the commander whose haste neither
	// creature needs. A move onto it keeps the move rule, which lets a
	// creature cast this turn take the Greaves for its attack.
	if before && (!mine(host) || target.SummoningSick && !hasKeyword(target, "haste") ||
		host.SummoningSick || st.enteredThisTurn(host.InstanceID)) {
		return false, false
	}
	g, ok := shieldOnlyGrant(src)
	if !ok {
		return false, false
	}
	// A creature for this turn only drops the Equipment as the turn ends
	// (CR 301.5c): the shield it would get lasts through no opponent's turn.
	if p.cfg.ShieldHostsLastTheTurn && target.CreatureThisTurnOnly && !host.CreatureThisTurnOnly {
		return false, true
	}
	// A target with a shield of its own is attachAddsNothing's to refuse.
	if !g.newOn(target).shields(target) {
		return false, false
	}
	worth := func(c *protocol.CardView) float64 {
		// With Config.ShieldCommanderBeforeCombat each host is worth what
		// it is without its Equipment, which stays when the host goes: a
		// Germ is a 0/0, not Kaldra Compleat's 5/5. Both phases read it so,
		// or the Greaves would move one way before combat and back after.
		if p.cfg.ShieldCommanderBeforeCombat {
			c = st.withoutEquipmentGrants(c)
		}
		bare := *c
		bare.Tapped, bare.SummoningSick = false, false
		bare.Abilities = slices.DeleteFunc(slices.Clone(c.Abilities), func(kw string) bool {
			return slices.Contains(g.pump.Keywords, kw)
		})
		share := attachProtectShare
		if mine(c) {
			share = attachCommanderProtectShare
		}
		return share * st.w.CreatureValue(&bare)
	}
	return worth(target)-worth(host) > float64(mana)*p.cfg.AttackTaxPenalty, true
}

// shieldOnlyGrant is src's grant when all src does is give its creature
// shroud or hexproof, with or without haste.
func shieldOnlyGrant(src *protocol.CardView) (attachGrant, bool) {
	for i := range src.AbilityRows {
		r := &src.AbilityRows[i]
		if r.Kind == "triggered" || r.Kind == "static" && !attachRowReads(r.Label) {
			return attachGrant{}, false
		}
	}
	g, ok := readAttachGrant(src)
	if !ok || g.pump.Power != 0 || g.pump.Toughness != 0 || g.pump.CantBeBlocked || len(g.protection) > 0 {
		return attachGrant{}, false
	}
	shield := false
	for _, kw := range g.pump.Keywords {
		switch kw {
		case "shroud", "hexproof":
			shield = true
		case "haste":
		default:
			return attachGrant{}, false
		}
	}
	return g, shield
}
