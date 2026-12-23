package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// library_horizon.go is Config.DrawsKeepHorizon (#7124): a card the bot
// draws and cannot keep costs a card of its library once the library
// left would last fewer than libraryHorizonTurns turns of the table's
// clock.
//
// #3615's lead audit (closeout1) found simic-ramp decking itself in 5 of
// the 11 leads it lost, every one at 40–142 life. The library clock
// (library_clock.go) keeps only two turns of cards, and PriceDrawRoom
// prices a card past the hand at a quarter of a card, so two things ran
// the library out while it was still well above that floor:
//
//   - Shamanic Revelation with 15–25 creatures out (seed 124803 round 9:
//     the library went from 56 to 24 and 12 cards were discarded at
//     cleanup). A card drawn and discarded is a quarter of a card of
//     choice, and a whole card of the library.
//   - Landfall draws on every extra land (Tatyova; Ancient Greenwarden
//     doubling them): 7–17 cards a round. LandfallKeepsLibrary stops
//     only the drop that empties the library.
//
// Replaying closeout1's five decking games showed a third way, the
// largest: fetch lands and land searches (Cultivate, Titania's Command)
// take a land from the library and set off Tatyova and Icetill Explorer,
// and Crucible-style land drops from the graveyard do it again and again
// (seed 124803 round 10: 44 cards to 13 in one turn).
//
// With the switch, once a move takes the library under the horizon floor
// (horizonFloor: libraryHorizonTurns turns of libraryClock), each card it
// takes there and the bot does not keep costs horizonCardCost: a card in
// hand, more the further under the floor the library ends. That covers
//
//   - a draw the bot chooses: the cards past its hand room (drawRoom);
//   - a land it puts onto the battlefield (its land drop, an effect's
//     land, a fetch's or a search's): its declared landfall draws past
//     the hand and its landfall mills, and for a fetch or a search the
//     land itself;
//   - and a land drop past RampWantCap mana sources is then priced as a
//     late land (lateLandShare, as puts.go prices an effect's land) plus
//     its landfall payoffs, not the flat LandValue.
//
// Off (BaselineConfig and the arena's `heuristic-drawspasthorizon`) these
// are priced as before.

// libraryHorizonTurns is how many turns of the library clock the bot
// keeps in its library before a card it cannot keep costs a card.
const libraryHorizonTurns = 5

// horizonFloor is the library the horizon keeps: libraryHorizonTurns
// turns of the clock.
func (p *Policy) horizonFloor(st *state) int {
	return int(libraryHorizonTurns*p.libraryClock(st) + 0.5)
}

// horizonOn reports whether the switch prices this seat's library: only
// once the clock has read the library at two of the bot's turns, since a
// horizon of five turns of the one-card default would refuse a search at
// a library of a few cards that no table has been seen to empty.
func (p *Policy) horizonOn(st *state) bool {
	return p.cfg.DrawsKeepHorizon && p.cfg.PriceLibraryClock && p.cfg.PriceDrawRoom &&
		st.seat != nil && st.seat.Library.Kind == "library" && st.view != nil &&
		len(p.libMarks) >= 2 && p.libGame == st.view.ID+"/"+st.me
}

// horizonLoss is how many of `taken` cards leaving the library cost a
// card: the ones the bot does not keep (`kept` of them go into a hand
// with room for them) that also take the library under horizonFloor.
// The cards kept are the first ones taken, so the ones under the floor
// are the ones it does not keep.
func (p *Policy) horizonLoss(st *state, taken, kept float64) float64 {
	if !p.horizonOn(st) || taken <= 0 {
		return 0
	}
	lost := taken - min(max(kept, 0), taken)
	if lost <= 0 {
		return 0
	}
	under := taken - max(float64(st.seat.Library.Count-p.horizonFloor(st)), 0)
	return min(lost, max(under, 0))
}

// horizonCardCost is what one card of the library under the horizon is
// worth when `taken` cards leave it: a card in hand (Weights.Hand), times
// how far under the floor the library ends, horizonFloor over the cards
// left. At 40 cards left of a floor of 50 a card is a card; at 10 it is
// five: the fewer turns the library has, the more each one buys.
func (p *Policy) horizonCardCost(st *state, taken float64) float64 {
	left := max(float64(st.seat.Library.Count)-taken, 1)
	return st.w.Hand * max(float64(p.horizonFloor(st))/left, 1)
}

// drawHorizonCost is what `n` cards drawn into a hand with `room` cards
// of room (drawRoom) cost the library, in Hand weight.
func (p *Policy) drawHorizonCost(st *state, n, room float64) float64 {
	lost := p.horizonLoss(st, n, min(max(room, 0), n))
	if lost <= 0 {
		return 0
	}
	return lost * p.horizonCardCost(st, n)
}

// landfallLibrary is the cards one land entering under the bot's control
// draws and mills through its declared landfall rows, times the triggers
// each land causes. playable is the part of mills declared
// mills_playable (Valakut Exploration's exile, #7367), counted only with
// Config.HorizonKeepsPlayableExile.
func (st *state) landfallLibrary(cfg Config) (draws, mills, playable int) {
	if st.view == nil {
		return 0, 0, 0
	}
	cards := st.view.Battlefield.Cards
	for i := range cards {
		c := &cards[i]
		if c.Controller != st.me {
			continue
		}
		for _, r := range c.AbilityRows {
			if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.LandfallPayoff != nil {
				draws += max(r.Purpose.LandfallPayoff.Draws, 0)
				mills += max(r.Purpose.LandfallPayoff.Mills, 0)
				if cfg.HorizonKeepsPlayableExile && r.Purpose.LandfallPayoff.MillsPlayable {
					playable += max(r.Purpose.LandfallPayoff.Mills, 0)
				}
			}
		}
	}
	k := st.landfallTriggers(cfg)
	return draws * k, mills * k, playable * k
}

// landsHorizonCost is what `lands` lands entering under the bot's
// control cost its library under the horizon, in Hand weight: their
// landfall draws past the hand and their landfall mills, and the lands
// themselves when they are `searched` from the library (a fetch, a
// Cultivate). `self` is the card that leaves the hand to put them there
// (the land itself for a land drop), nil for none. A landfall draw the
// move is credited a card for (landfallRowValue, with `credited`) is
// charged that card back as well.
func (p *Policy) landsHorizonCost(st *state, lands int, searched, credited bool, self *protocol.CardView) float64 {
	if lands <= 0 || !p.horizonOn(st) {
		return 0
	}
	d, m, pl := st.landfallLibrary(p.cfg)
	taken := lands * (d + m)
	if searched {
		taken += lands
	}
	if taken <= 0 {
		return 0
	}
	draws := float64(lands * d)
	keptDraws := min(max(st.drawRoom(self), 0), draws)
	// #7367: a card exiled that the bot may play (Valakut Exploration's)
	// is kept like a card drawn, and needs no room in hand.
	kept := keptDraws + float64(lands*pl)
	lost := p.horizonLoss(st, float64(taken), kept)
	if lost <= 0 {
		return 0
	}
	cost := lost * p.horizonCardCost(st, float64(taken))
	if credited {
		// landfallRowValue credited each draw a card: the ones not kept
		// are charged it back.
		cost += st.w.Hand * min(lost, draws-keptDraws)
	}
	return cost
}

// landDropHorizonValue is the land drop's price `v` once its landfall
// draws and mills dig under the library horizon: past RampWantCap mana
// sources the land is a late land (lateLandShare of a mana source, as an
// effect's land is priced in puts.go) plus what the bot's landfall
// payoffs pay for it, less what it costs the library. ok is false when
// the horizon does not reach the drop.
func (p *Policy) landDropHorizonValue(st *state, v float64, land *protocol.CardView) (float64, bool) {
	cost := p.landsHorizonCost(st, 1, false, false, land)
	if cost <= 0 {
		return v, false
	}
	if st.manaSources() >= p.cfg.RampWantCap {
		v = min(v, st.w.ManaSource*lateLandShare+p.landfallValue(st, 1))
	}
	return v - cost, true
}
