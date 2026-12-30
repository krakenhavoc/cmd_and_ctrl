package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// land_give_up_entry.go is Config.LandGiveUpKeepsEntry (#7911, #3615
// judged61): a land given up is also worth the entry it gives a land in
// the bot's hand.
//
// landGiveUpColors priced a land given up by the colours it makes. In
// judged61's `judged-22173c63-1664-s3` (deal 6161203, seat 3, turn 10)
// Yuma, Proud Protector's "sacrifice a land" took the Forest beside
// Sunpetal Grove, Spectator Seating, Command Tower and a Mountain. The
// bot held Canopy Vista, which enters tapped unless its controller
// controls two or more basic lands, and the Forest was one of the two
// basics. The Vista was played next and entered tapped.
//
// With the switch on, a land given up costs landGiveUpEntryPrice for
// each land in the bot's hand that would enter untapped now (landEntry:
// a battle land's basics, a checkland's land types, a slowland's land
// count, a fastland's) and would enter tapped without it. The price is
// the gap between an untapped and a tapped mana source that
// searchShortColorBonus names: the land costs one mana on the turn it
// is played. It is added to landGiveUpColors, so every give-up site
// that reads the colours reads it too: Yuma's sacrifice, an edict, a
// cost's land, a put back.

// landGiveUpEntryPrice is what a land in hand that would enter tapped
// costs when it would have entered untapped.
const landGiveUpEntryPrice = 0.45

// landGiveUpEntryCost is the entry price of giving up land c, which the
// bot controls: landGiveUpEntryPrice for each land in hand whose entry
// c turns from untapped to tapped. Zero with the switch off and for a
// card that is not one of the bot's lands on the battlefield.
func (p *Policy) landGiveUpEntryCost(st *state, c *protocol.CardView) float64 {
	if !p.cfg.LandGiveUpKeepsEntry || c == nil || !isLand(c) || st.seat == nil || c.Controller != st.me || st.bf[c.InstanceID] == nil {
		return 0
	}
	var without *state
	var v float64
	for i := range st.seat.Hand.Cards {
		h := &st.seat.Hand.Cards[i]
		if !isLand(h) || p.landEntry(st, h) != "untapped" {
			continue
		}
		if without == nil {
			without = st.withoutPermanent(c.InstanceID)
		}
		if p.landEntry(without, h) == "tapped" {
			v += landGiveUpEntryPrice
		}
	}
	return v
}

// withoutPermanent is st with the permanent of instance ID id gone from
// the battlefield index: the board once it is given up.
func (st *state) withoutPermanent(id string) *state {
	next := *st
	next.bf = make(map[string]*protocol.CardView, len(st.bf))
	for _, c := range st.bfCards() {
		k := c.InstanceID
		if k != id {
			next.bf[k] = c
		}
	}
	return &next
}
