package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_fog.go is Config.BlockHeldFog (#3615, blocks1): a chump is not
// spent on damage a Fog the bot holds will prevent.
//
// After blockers are declared, shieldSave (shield_save.go) casts a held
// shield that declares `prevent` (Riot Control, Holy Day, Moment's
// Peace, Fog) whenever the combat damage left coming at the bot is
// lethal. decideBlock did not know that: facing lethal it chumped with
// whatever it had, then cast the Fog, which prevented the very damage
// the chumps had died to stop. In blocks1's blind audit it did so in
// all three windows where it held Riot Control, twice sending Zinnia,
// its commander, to the command zone (seeds 142009, 142403 and 142406).
//
// With the switch on, when the damage the declaration as it stands
// lets through is lethal and the bot holds such a spell it can cast
// now, a block is worth no life: it is scored for what it kills and
// loses only, and only while what it lets through is still lethal, so
// the Fog still comes. The planeswalker's loyalty (block_walker.go) is
// unchanged: a Fog that prevents damage to the bot does not save it.

// heldCombatFog reports whether the bot holds a shield spell that
// declares `prevent`, at instant speed, that its open mana pays for.
//
// With Config.HeldFogReadsCantCast (#3615 judged25) a card stamped
// `cant_cast` is not one: the stamp is the cast gate's own refusal
// (Dragonlord Dromoka's "your opponents can't cast spells during your
// turn"), so shieldSave will never be offered the Fog.
//
// With Config.HeldFogPaysColors (#3615 data66) the Fog's cost is paid out
// of the bot's open mana colour by colour (payMana), not only counted: a
// {G} Fog behind one untapped Clifftop Retreat is no Fog, since the land
// makes R or W. Off, a card whose mana value is within the open mana is.
//
// With Config.HeldFogReadsFullShields (#9884) a shield is whatever
// Policy.shieldSpell, the cast side's test, accepts: Take the Bait's
// `combat_grant` beside its `prevent` no longer hides it, so the bot
// doesn't chump with its commander and then cast it anyway. Off, only
// isShieldSpell's purely defensive spells count.
func (p *Policy) heldCombatFog(st *state) bool {
	if !p.cfg.BlockHeldFog || !p.cfg.PriceShieldSaves || st.seat == nil || st.myTurn || p.shieldOnStack(st) {
		return false
	}
	mana := st.openManaOf(st.me)
	var units []manaUnit
	if p.cfg.HeldFogPaysColors {
		units = st.manaAvailable(p.manaModel(st))
	}
	for i := range st.seat.Hand.Cards {
		c := &st.seat.Hand.Cards[i]
		if !instantSpeed(c) || !p.heldFogShield(c) || !c.Purpose.Declares("prevent") {
			continue
		}
		if p.cfg.HeldFogReadsCantCast && c.CantCast != "" {
			continue
		}
		if p.cfg.HeldFogPaysColors {
			if _, ok := payMana(units, parseManaCost(c.ManaCost, 0), nil); ok {
				return true
			}
			continue
		}
		if manaValue(c.ManaCost, 0) <= mana {
			return true
		}
	}
	return false
}

// instantSpeed reports whether a card in hand can be cast in another
// player's combat: an instant, or a card with flash.
func instantSpeed(c *protocol.CardView) bool {
	return strings.Contains(strings.ToLower(c.TypeLine), "instant") || hasKeyword(c, "flash")
}

// heldFogShield is the shield test heldCombatFog applies to a card in
// hand: Policy.shieldSpell with Config.HeldFogReadsFullShields, else
// isShieldSpell (#9884).
func (p *Policy) heldFogShield(c *protocol.CardView) bool {
	if p.cfg.HeldFogReadsFullShields {
		return p.shieldSpell(c, castParams{})
	}
	return isShieldSpell(c, castParams{})
}
