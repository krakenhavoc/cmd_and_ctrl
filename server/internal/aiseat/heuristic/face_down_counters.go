package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// face_down_counters.go is #7635's Config.PriceTurnedUpCounters: the body
// of a morph, megamorph or disguise cast whose card gets +1/+1 counters as
// it is turned face up (CR 614.1e, 708.11).
//
// A face-down cast is priced as the card it is, on the reading that it will
// be turned up. For most cards that is the printed body. Hooded Hydra's is
// a 0/0 that turns up with five counters, so the cast was worth less than
// any vanilla creature, and the bot passed with Swords to Plowshares held
// up and three lands open (judged-ac717378-377-s2).
//
// The counters count only when the mana to turn it up is in sight: what
// the bot's sources make plus the lands it holds, two at most, since it
// plays one a turn. Otherwise the body is the 2/2 it stays (CR 708.2a).
// Colours are not checked, and a card that turns creatures up for free
// (Kaust, Eyes of the Glade) is not read: nothing on the wire says so.

// turnUpLandDrops is how many of the lands in hand count toward the mana
// that turns a face-down permanent up.
const turnUpLandDrops = 2

// faceDownBody is card as a cast by cp's cost prices its body: a copy with
// its turned-up counters on, or as a 2/2, for a face-down cast of a card
// that declares such counters; card itself for every other cast.
func (p *Policy) faceDownBody(st *state, card *protocol.CardView, cp castParams) *protocol.CardView {
	if !p.cfg.PriceTurnedUpCounters || card == nil || cp.AlternativeCost == "" ||
		card.Purpose == nil || card.Purpose.TurnedFaceUp == nil || card.Purpose.TurnedFaceUp.EntryCounters == nil {
		return card
	}
	n := 0
	for _, e := range *card.Purpose.TurnedFaceUp.EntryCounters {
		if e.Kind == "+1/+1" {
			n += e.Amount
		}
	}
	for i := range card.AlternativeCosts {
		ac := &card.AlternativeCosts[i]
		if ac.Key != cp.AlternativeCost || ac.TurnUpCost == "" || n <= 0 {
			continue
		}
		body, purpose := *card, *card.Purpose
		// The entry counters are the face-up cast's; a face-down permanent
		// enters with none.
		purpose.EntryCounters = nil
		body.Purpose = &purpose
		if st.canTurnUp(card, ac.TurnUpCost) {
			body.Power += n
			body.Toughness += n
		} else {
			body.Power, body.Toughness = 2, 2
		}
		return &body
	}
	return card
}

// canTurnUp reports whether the bot will have the mana for cost within its
// next two land drops.
func (st *state) canTurnUp(card *protocol.CardView, cost string) bool {
	drops := 0
	hand := st.seatHand()
	for i := range hand {
		if h := &hand[i]; isLand(h) && h.InstanceID != card.InstanceID && drops < turnUpLandDrops {
			drops++
		}
	}
	return st.manaSources()+drops >= manaValue(cost, 0)
}
