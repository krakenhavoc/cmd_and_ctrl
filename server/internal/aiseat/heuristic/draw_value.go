package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// draw_value.go prices the cards a spell puts into its controller's
// hand by how many it will put there on this board (#6593).
//
// A draw whose amount was not a printed number had no declared purpose,
// so the heuristic priced it by its mana value: Pull from Tomorrow for
// X=5 and for X=1 the same, Shamanic Revelation with no creatures as
// readily as with six, Fact or Fiction below a creature of its cost. The
// catalog now declares what each one counts (DrawsIsX, DrawsCounted,
// PileSplit), and this file turns that into cards:
//
//   - DrawsIsX: the X the move announces (half of it, rounded down,
//     with HalvesX: Hydroid Krasis, #7138);
//   - DrawsCounted "creatures": the creatures the bot controls;
//   - DrawsCounted "greatest_power_non_human": the greatest power among
//     its non-Human creatures;
//   - DrawsCounted "greatest_power": the greatest power among all its
//     creatures (#6790, Garruk, Primal Hunter's −3, an activated row);
//   - DrawsCounted "sacrificed_power": the power of the creature the
//     activation's cost sacrifices (#6790, Greater Good);
//   - DrawsCounted "creatures_with_plus_one_counter": its creatures with
//     a +1/+1 counter (#6655, Armorcraft Judge);
//   - DrawsCounted "subtype_you_control": its permanents of the declared
//     subtype (#8385, Champion of Dusk, subtype_draws.go);
//   - PileSplit n: the pile the bot keeps of an opponent's split. The
//     bot takes the pile worth more, so whatever the split, it keeps at
//     least half of what the n cards are worth: n/2 cards, 2.5 of 5
//     (Config.PricePileHalf). Off, it is (n−1)/2 cards, 2 of 5: the
//     smaller pile of a near-even split, which the bot never takes.
//
// Config.PriceDrawRoom: a card past the hand the bot can hold through
// its next cleanup is discarded there (CR 514.1), so it is worth only
// DrawOverflowShare of a card (the bot keeps the best of them). The room
// is the hand-size cap less the cards held after the cast, plus one
// card the bot plays before that cleanup on its own turn (the land drop
// or a cast) and two on an opponent's (it draws one and plays a land and
// a spell before its own cleanup).

// drawOverflowShare is what a card drawn past the hand-size room is
// worth, as a share of a card in hand: the choice of what to discard.
const drawOverflowShare = 0.25

// drawnCards is how many cards a purpose puts into the bot's hand on
// this board, with `x` the announced X, and a pile split's kept pile at
// half the cards revealed when pileHalf is set.
func (st *state) drawnCards(ps purposeSet, x int, pileHalf bool) float64 {
	n := float64(ps.draws)
	if ps.drawsX {
		if ps.halvesX {
			// #7138: Hydroid Krasis draws half X, rounded down.
			n += float64(max(x, 0) / 2)
		} else {
			n += float64(max(x, 0))
		}
	}
	switch ps.drawsCounted {
	case "creatures":
		n += float64(st.controlledCreatures(false))
	case "greatest_power_non_human":
		n += float64(st.greatestPower(true))
	case "greatest_power":
		// #6790: Garruk, Primal Hunter's −3.
		n += float64(st.greatestPower(false))
	case "creatures_with_plus_one_counter":
		// #6655: Armorcraft Judge (plan_counted_draw.go counts the Judge
		// itself when it enters with a counter).
		st.eachOwnCreature(false, func(c *protocol.CardView) {
			if c.Counters["+1/+1"] > 0 {
				n++
			}
		})
	}
	if ps.drawsCounted == drawsSubtypeYouControl {
		// #8385 (subtype_draws.go): Champion of Dusk's Vampires.
		n += float64(st.permanentsOfSubtype(ps.drawCountSubtype))
	}
	if ps.drawsCounted == drawsOneAndOtherSpells {
		// #10226 (own_cast_draws.go): Lock and Load's one card and one
		// for each instant and sorcery the bot cast before it this turn.
		n += float64(1 + st.ownInstantsSorceriesCast(nil))
	}
	if ps.drawsCounted == drawsOpponentsLostLife {
		// #7620 (after_combat_rows.go): Kaito, Bane of Nightmares' 0.
		n += st.lifeLossDraws()
	}
	// "sacrificed_power" counts nothing here: the activation reads it
	// off its sacrifice pick first (countSacrificedDraws).
	switch {
	case ps.pileSplit > 1 && pileHalf:
		n += float64(ps.pileSplit) / 2
	case ps.pileSplit > 1:
		n += float64(ps.pileSplit-1) / 2
	}
	return n
}

// controlledCreatures counts the creatures the bot controls, leaving out
// Humans when nonHuman is set.
func (st *state) controlledCreatures(nonHuman bool) int {
	n := 0
	st.eachOwnCreature(nonHuman, func(*protocol.CardView) { n++ })
	return n
}

// greatestPower is the greatest power among the creatures the bot
// controls (non-Human ones when nonHuman is set), zero with none.
func (st *state) greatestPower(nonHuman bool) int {
	best := 0
	st.eachOwnCreature(nonHuman, func(c *protocol.CardView) { best = max(best, c.Power) })
	return best
}

func (st *state) eachOwnCreature(nonHuman bool, f func(*protocol.CardView)) {
	if st.view == nil {
		return
	}
	cards := st.view.Battlefield.Cards
	for i := range cards {
		c := &cards[i]
		if c.Controller != st.me || !isCreature(c) || (nonHuman && isType(c, "human")) {
			continue
		}
		f(c)
	}
}

// drawsValue is what `n` cards put into the bot's hand are worth: Hand
// each, and drawOverflowShare of that for the ones past the room under
// Config.PriceDrawRoom. `self` is the card being cast, which leaves the
// hand.
func (p *Policy) drawsValue(st *state, n float64, self *protocol.CardView) float64 {
	return p.drawsValueAt(st, n, self, p.drawnCardShare(st, n))
}

// drawsValueAt is drawsValue with each card worth q × Weights.Hand: the
// library's share (drawn_cards_library.go), or 1 for cards already known
// to be lands (revealed_lands.go).
func (p *Policy) drawsValueAt(st *state, n float64, self *protocol.CardView, q float64) float64 {
	if n <= 0 {
		return 0
	}
	// #6920: an opponent's Sheoldred charges each card (draw_punisher.go).
	punish, dies := st.drawPunishCost(p.cfg, n)
	if dies {
		return suicideValue
	}
	return p.drawsValueUnpunishedAt(st, n, self, q) - punish
}

// drawsValueUnpunished is drawsValue before the opponents' per-draw
// punishers.
func (p *Policy) drawsValueUnpunished(st *state, n float64, self *protocol.CardView) float64 {
	return p.drawsValueUnpunishedAt(st, n, self, p.drawnCardShare(st, n))
}

func (p *Policy) drawsValueUnpunishedAt(st *state, n float64, self *protocol.CardView, q float64) float64 {
	hand := st.w.Hand * q
	// #6790 (library_clock.go): a draw past the library's last card
	// loses the game, and the cards under the clock's floor buy nothing.
	drawn := n
	n, decks := p.libraryDraws(st, n)
	if decks {
		return suicideValue
	}
	if !p.cfg.PriceDrawRoom {
		if n <= 0 {
			return 0
		}
		return hand * n
	}
	room := st.drawRoom(self)
	// #7124 (library_horizon.go): a card past the room drawn under the
	// horizon costs a card of the library.
	cost := p.drawHorizonCost(st, drawn, room)
	switch {
	case n <= 0:
		return -cost
	case n <= room:
		return hand*n - cost
	}
	kept := max(room, 0)
	return hand*(kept+drawOverflowShare*(n-kept)) - cost
}

// drawRoom is how many more cards the bot can hold through its next
// cleanup step: a very large number with no maximum hand size.
func (st *state) drawRoom(self *protocol.CardView) float64 {
	if st.seat == nil || st.seat.MaxHandSize < 0 {
		return 1 << 20
	}
	held := st.seat.Hand.Count
	if self != nil && st.mine[self.InstanceID] != nil && held > 0 {
		held--
	}
	plays := 2
	if st.myTurn {
		plays = st.ownTurnPlays(self)
	}
	if st.drawAtEndStep {
		plays = st.endStepDrawPlays()
	}
	return float64(st.seat.MaxHandSize - held + plays)
}

// countSacrificedDraws turns a "sacrificed_power" count (#6790: Greater
// Good's "draw cards equal to the sacrificed creature's power") into the
// cards the move's sacrifice pick draws: the picked creature's power,
// none with no pick.
func (st *state) countSacrificedDraws(ps *purposeSet, sacrificed []string) {
	if ps.drawsCounted != "sacrificed_power" {
		return
	}
	ps.drawsCounted = ""
	for _, id := range sacrificed {
		if c := st.bf[id]; c != nil && isCreature(c) {
			ps.draws += max(c.Power, 0)
			return
		}
	}
}

// Config.EndStepDrawRoom (#6770): a draw instant held in the bot's own
// main phase for the end step before its turn (eot_draws.go) was priced
// as if it resolved now, its cards past the room discarded in this
// turn's cleanup. They are not: cast in that end step, they are in hand
// through the bot's whole next turn, with every land it has untapped.
// Pull from Tomorrow held for X=8 on ten lands and a hand of six was
// worth 3.5 cards (two kept, six at a quarter) beside that turn's
// development, and the development won every time.
//
// So while a held draw is priced (holdCards, drawLadder), the cards
// the bot plays before its next cleanup are what its next turn plays
// out of a hand it draws into: one spell for each endStepPlayMana of its
// mana sources and the land drop, less the card its draw step adds, and
// never fewer than the two of any opponent's turn.

// endStepPlayMana is the mana a card the bot plays in its next turn
// costs, on average: a Commander deck's spells are about three.
const endStepPlayMana = 3

// endStepDrawPlays is how many cards the bot plays before its next
// cleanup from a hand it draws into in the end step before its turn.
func (st *state) endStepDrawPlays() int {
	return max(2, st.manaSourcesTotal()/endStepPlayMana)
}

// endStepDrawValue is v, the price of m in this main phase, with its
// cards priced as drawn in the end step before the bot's turn
// (Config.EndStepDrawRoom): the change in valueOf, added to v.
func (p *Policy) endStepDrawValue(st *state, m legal.Move, v float64) float64 {
	if !p.cfg.EndStepDrawRoom || !p.cfg.PriceDrawRoom || !st.myTurn || st.drawAtEndStep {
		return v
	}
	now, _ := p.valueOf(st, m)
	st.drawAtEndStep = true
	later, _ := p.valueOf(st, m)
	st.drawAtEndStep = false
	return v + later - now
}
