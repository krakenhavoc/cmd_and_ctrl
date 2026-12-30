package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// seen_fog.go is Config.AttackReadsSeenFog (#9262, the #8362 look-ahead
// series, ADR 0247 §3): no all-in swing at a seat is read as a kill when
// the bot's seat has been shown a fog in that seat's hand that the seat
// can cast in the bot's combat.
//
// lethalPush (combat.go) priced a swing at a seat as its death whenever
// the attackers' damage past its blockers reached its life. A Holy Day
// the bot had been shown in that hand, with a Plains open, was one more
// unseen card: the bot swung everything, the fog prevented the damage,
// and the table's crack-back met an empty board.
//
// A fog here is a spell that prevents combat damage and does nothing
// else (shield_save.go's plainFog: Holy Day, Moment's Peace, Fog), or one
// that keeps combat damage off its controller (fullShieldSpell), cast at
// instant speed, its mana cost (X at zero) within the seat's open mana,
// colour by colour. With one seen, lethalPush reports no kill at that
// seat, so the swing is priced as any other attack, crack-back and
// reserve included.
//
// Only what the seat has been shown is read: a hand card without
// KnownByYou, a library and another seat's hand never are
// (seen_fog_internal_test.go).

// seenFog reports whether the bot's seat has been shown, in opponent
// seat's hand, a fog that seat's open mana pays for now.
func (st *state) seenFog(seat string) bool {
	if seat == st.me {
		return false
	}
	for i := range st.view.Seats {
		s := &st.view.Seats[i]
		if s.ID != seat {
			continue
		}
		for j := range s.Hand.Cards {
			if st.seenFogCastable(seat, &s.Hand.Cards[j]) {
				return true
			}
		}
	}
	// #9263: and one its grant lets it cast from exile (seen_exile.go).
	plays := st.seenExilePlays(seat, exileNow)
	for j := range plays {
		if st.seenFogCastable(seat, &plays[j]) {
			return true
		}
	}
	return false
}

// seenFogCastable reports whether c, a card in seat's hand, is a fog the
// bot's seat has been shown and that seat's open mana pays for now.
func (st *state) seenFogCastable(seat string, c *protocol.CardView) bool {
	if !c.KnownByYou || c.Name == "" || c.ManaCost == "" || !instantSpeed(c) {
		return false
	}
	if !plainFog(c, castParams{}) && !fullShieldSpell(c, castParams{}) {
		return false
	}
	total, need := minManaNeeds(c.ManaCost)
	if total > st.openManaOf(seat) {
		return false
	}
	for color, n := range need {
		if st.openSourcesOf(seat, color) < n {
			return false
		}
	}
	return true
}

// fogRace is the two-turn race's estimate for swing at def under
// Config.RaceReadsSeenFog (#9457): def casts the fog the bot has seen, so
// NOW is zero and nothing dies on either side. The defender needs no
// blocks to meet it, my attackers are tapped and not home for the
// crack-back, and NEXT is my survivors, which is all of them, into every
// creature def has. Before it, seenFogTable's Giant raced on "6 now + 8
// next" into the Holy Day that prevents the 6.
func (st *state) fogRace(def *SeatEval, swing []*protocol.CardView) raceEval {
	ans := answer{blocked: map[string]bool{}, mineDead: map[string]bool{}, dead: map[string]bool{}}
	e := raceEval{
		d:        defence{deadDef: ans.dead, blockedMine: ans.blocked},
		mineDead: ans.mineDead,
		ans:      ans,
		fogged:   true,
	}
	e.next = st.raceNext(def, swing, ans)
	return e
}
