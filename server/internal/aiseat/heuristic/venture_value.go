package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// venture_value.go is Config.PriceVentures (#8338): a spell, an enters
// effect or an activated row that ventures into the dungeon (CR 701.49,
// Purpose.Ventures), priced at the room it would enter.
//
// venture.go answers the two venture prompts, but nothing priced the
// venture itself before the prompt came: Bar the Gate was a counterspell
// proxy, Veteran Dungeoneer a 1/1 for three, and Dungeon Map's row the
// flat ActivateBase, whatever room they would reach. The cards now
// declare how many times they venture, and with the switch on each one
// is worth VentureWeight of the room venture.go would pick next:
//
//   - in a dungeon, the best room an arrow from the marker's room leads
//     to (ventureRoomValue, as the "choose the next room" prompt prices
//     it);
//   - in its bottommost room, or in no dungeon, the best dungeon to
//     enter (ventureDungeonValue, as the "choose a dungeon" prompt
//     prices it): CR 701.49c completes the dungeon and starts a new one.
//
// A second venture from the same effect is priced at the same room: the
// marker moves, but the board it is priced on does not.

// nextVentureValue is what one venture is worth to the bot now, before
// VentureWeight.
func (st *state) nextVentureValue() float64 {
	return st.nextVentureValueInto("")
}

// nextVentureValueInto is nextVentureValue for a venture into the dungeon
// keyed `into` (CR 701.49d: "venture into Undercity"): a marker in any
// dungeon still advances there, and one in no dungeon or in a bottommost
// room enters `into`. Empty is a plain venture.
func (st *state) nextVentureValueInto(into string) float64 {
	var d *protocol.DungeonView
	for i := range st.view.Seats {
		if st.view.Seats[i].ID == st.me {
			d = st.view.Seats[i].Dungeon
			break
		}
	}
	if d != nil {
		for _, r := range d.Rooms {
			if r.Key != d.Room || len(r.LeadsTo) == 0 {
				continue
			}
			ch := &protocol.PendingChoiceView{PickOptions: make([]protocol.PickOptionView, len(r.LeadsTo))}
			for i, k := range r.LeadsTo {
				ch.PickOptions[i] = protocol.PickOptionView{Dungeon: d.Key, Room: k}
			}
			best := 0.0
			for i := range ch.PickOptions {
				idx := i
				if v, _, ok := st.ventureRoomValue(ch, &idx); ok && (i == 0 || v > best) {
					best = v
				}
			}
			return best
		}
	}
	if into != "" {
		return st.ventureDungeonValue(into)
	}
	// No dungeon, or the bottommost room: the venture enters a new one
	// (the venture-into-only Undercity is not on offer, CR 701.49d).
	best := 0.0
	for _, k := range []string{"lost-mine-of-phandelver", "dungeon-of-the-mad-mage", "tomb-of-annihilation"} {
		best = max(best, st.ventureDungeonValue(k))
	}
	return best
}

// ventureValue prices n ventures (see the file comment): zero with the
// switch off or none declared.
func (p *Policy) ventureValue(st *state, n int) float64 {
	if !p.cfg.PriceVentures || n <= 0 {
		return 0
	}
	return p.cfg.VentureWeight * float64(n) * st.nextVentureValue()
}

// ventureCastValue is a cast's declared ventures.
func (p *Policy) ventureCastValue(st *state, card *protocol.CardView, cp castParams) float64 {
	if card == nil {
		return 0
	}
	// #8338: and its triggered rows' (venture_triggers.go).
	v := p.ventureTriggerValue(st, card)
	v += p.ventureConditionValue(st, card) // venture_conditions.go
	// #8338: a modal spell's ventures are its chosen modes' (You Find a
	// Cursed Idol's third), read as castPurpose reads the rest of them.
	if p.cfg.PriceModeVentures && card.Modes != nil && len(cp.Modes) > 0 {
		n := 0
		for _, m := range cp.Modes {
			if m >= 0 && m < len(card.Modes.Options) && card.Modes.Options[m].Purpose != nil {
				n += card.Modes.Options[m].Purpose.Ventures
			}
		}
		if n > 0 {
			return v + p.ventureValue(st, n)
		}
	}
	if card.Purpose != nil {
		v += p.ventureValue(st, card.Purpose.Ventures)
	}
	return v
}
