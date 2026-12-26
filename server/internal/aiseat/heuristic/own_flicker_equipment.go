package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// own_flicker_equipment.go is Config.FlickerChargesEquipment (#8372,
// bot147): a declared flicker of the bot's own creature costs the
// Equipment it is wearing.
//
// A flickered permanent comes back as a new object (CR 400.7), so an
// Equipment attached to it is left on the battlefield unattached
// (CR 301.5c, and the "becomes unattached" state-based check of
// CR 704.5n). ownFlickerValue (flicker_picks.go) charged such a flicker
// nothing: a host with no enters row gained 0, which ties "choose no
// target" and is listed first. In bot147's voltron games Sword of Hearth
// and Home's combat-damage trigger exiled the bot's own suited-up
// creature in 7 of its 8 triggers, at +0.40 a pick, while declining
// still fetches the land: Aurelia with Bonesplitter, Sword of Hearth and
// Home, Kaldra Compleat, Embercleave and Loxodon Warhammer on 1472006
// T10, re-equipped the turn before for 16 mana.
//
// The charge is what equipping each one again costs: SpellPerMana per
// mana of its equip cost (Purpose.EquipCost). Only the bot's own
// Equipment counts; an opponent's on the bot's creature falling off is
// no loss. Auras attached to the flickered permanent are #8223's.

// flickerEquipmentLoss is what flickering the bot's own permanent c costs
// in the bot's Equipment attached to it; zero with the switch off.
func (p *Policy) flickerEquipmentLoss(st *state, c *protocol.CardView) float64 {
	if !p.cfg.FlickerChargesEquipment || c == nil || c.Controller != st.me {
		return 0
	}
	// Whole mana, summed before the one multiply, so the map's order
	// can't move the price's last bit (lockstep replays).
	mana := 0
	for _, e := range st.bf {
		if e == nil || e.Controller != st.me || e.AttachedTo == nil || e.AttachedTo.Kind != "card" ||
			e.AttachedTo.ID != c.InstanceID || !isType(e, "equipment") {
			continue
		}
		n := 1
		if e.Purpose != nil && e.Purpose.EquipCost != "" {
			n = max(manaValue(e.Purpose.EquipCost, 0), 1)
		}
		mana += n
	}
	return p.cfg.SpellPerMana * float64(mana)
}
