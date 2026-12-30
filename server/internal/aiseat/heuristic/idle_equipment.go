package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// idle_equipment.go is #6768's Config.IdleEquipmentKeep: an Equipment in
// hand is a poor keeper while the bot's Equipment already outnumbers the
// creatures that could carry it.
//
// The cleanup discard priced Lightning Greaves at its board value (1.70)
// with Swiftfoot Boots on the battlefield and no creature of the bot's to
// wear either, and threw away Swords to Plowshares (1.00) with Adeline,
// Resplendent Cathar across the table (judged-4cb170f6-613-s3, B 11008,
// R4: the seat lost to Adeline's commander damage next round). An
// Equipment does nothing on its own (CR 301.5): it grants what it grants
// only to the creature it is attached to. While the bot controls at
// least as many noncreature Equipment as creatures, a second one in hand
// has no creature to go on that the first could not take, so it keeps
// IdleEquipmentKeep of its keep value. A creature that is an Equipment
// (reconfigure) is a body of its own and is left alone, and so is every
// other card.
//
// Two floors for removal in this discard were tried and dropped (45.8%
// and 48.6% head to head, #6768); this leaves removal's price alone and
// lowers only the card that does nothing.

// idleEquipmentKeep scales v, the keep value of the bot's own hand card
// c, by IdleEquipmentKeep when c is an Equipment that would wait for a
// creature. v unchanged otherwise and with the knob at 0.
func (st *state) idleEquipmentKeep(cfg Config, c *protocol.CardView, v float64) float64 {
	if cfg.IdleEquipmentKeep <= 0 || c == nil || !isEquipment(c) || isCreature(c) {
		return v
	}
	equipment, creatures := 0, 0
	for _, b := range st.bfCards() {
		if b.Controller != st.me {
			continue
		}
		switch {
		case isCreature(b):
			creatures++
		case isEquipment(b):
			equipment++
		}
	}
	if equipment == 0 || equipment < creatures {
		return v
	}
	return v * cfg.IdleEquipmentKeep
}
