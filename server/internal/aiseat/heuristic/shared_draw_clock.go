package heuristic

// shared_draw_clock.go is #10440 (data201): a shared draw-step engine's
// own extra cards are priced against the library clock (#6790,
// library_clock.go), as the bot's declared draws already are.
//
// sharedDrawCastValue (#8309) charges the cards such an engine gives the
// opponents, and the flat permanent price stands for the bot's own extra
// card. That card is worth nothing once it comes from under the clock's
// floor. In seed 20110800, round 13 (seq 3134), group-hug was heads-up
// with 15 cards against boros-voltron's 44, its library losing about six
// a turn to Kami of the Crescent Moon, Temple Bell and Kynaios and Tiro,
// and it cast Rites of Flourishing at +0.00 with leftover mana. It lost
// to an empty library three rounds later at 11 life (CR 704.5b).
//
// With PriceLibraryClock on, each of the bot's next engineTurns draw
// steps is read at the library it will have then: the cards it has now,
// less a clock (with the engine's own cards on top) per turn. A step whose
// library is under the floor by then takes back the engine's cards that
// step at a hand card each. An early cast with a full library is priced
// as before. Off, the cast is priced as before.

// sharedDrawClockCost is what the bot's own per cards a draw step from a
// shared engine cost under the library clock: zero or a negative.
func (p *Policy) sharedDrawClockCost(st *state, per int) float64 {
	if !p.cfg.PriceLibraryClock || per <= 0 || st.seat == nil || st.seat.Library.Kind != "library" {
		return 0
	}
	lib := st.ownLibraryLeft(p.cfg)
	clock := p.libraryClock(st) + float64(per)
	floor := float64(p.libraryFloor(st))
	v := 0.0
	for k := 1; k <= engineTurns; k++ {
		if lib-float64(k)*clock < floor {
			v -= st.w.Hand * float64(per)
		}
	}
	return v
}
