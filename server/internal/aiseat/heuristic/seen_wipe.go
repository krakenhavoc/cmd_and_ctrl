package heuristic

import (
	"strconv"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// seen_wipe.go is Config.ShieldHoldReadsSeenWipe and
// Config.CastReadsSeenWipe (#9262, the #8362 look-ahead series, ADR 0247
// §3): the shield hold and a permanent's cast read a wipe the bot's seat
// has been shown in an opponent's hand.
//
// The view keeps only the cards of another seat's hand that this seat
// knows (keepKnownInHandZone), each with KnownByYou set. Three readers
// used them before: counter_known.go (a seen counterspell),
// one_draw_lethal.go and one_draw_win.go. The shield hold (holdup.go's
// shieldHoldValue) gave every hand of holdWipeHand cards the same flat
// holdWipeChance, a Wrath of God the bot had been shown counting as one
// more unseen card, and a creature was cast into that Wrath at its whole
// price.
//
// A seen wipe counts when it is castable before the bot's next turn: its
// mana cost, X at zero, within the mana the seat's permanents make in a
// turn, colour by colour, since the seat untaps before it casts a
// sorcery. Then:
//
//   - THE SHIELD HOLD reads the wipe chance as seenWipeShare for that
//     seat, and counts a seen card that is no castable wipe out of the
//     hand holdWipeHand is measured against, so a hand of three that the
//     bot has seen whole, with no wipe in it, no longer reads as a wipe
//     risk (ShieldHoldReadsSeenWipe);
//   - A PERMANENT'S CAST is charged seenWipeShare of its board value
//     times the share the sweep removes of it (sacrifice.go's
//     sweepRemoves, X at the seat's mana less the cost), the largest over
//     the opponents, so a creature waits in hand for the wipe instead of
//     joining the board it takes (CastReadsSeenWipe).
//
// Nothing the seat hasn't been shown is read: an opponent's hand card
// without KnownByYou, its library and the bot's own hand never are
// (seen_wipe_internal_test.go).

// seenWipeShare is the chance an opponent casts a wipe the bot has seen
// in its hand, and that its mana pays for, before the bot's next turn:
// high, short of certain, since it may wait for a bigger board.
const seenWipeShare = 0.75

// seenWipe is the sweep of the first wipe the bot's seat has been shown
// in opponent seat's hand that the seat's mana pays for on its turn, and
// the X it could pay; nil when there is none.
func (st *state) seenWipe(seat string) (*protocol.SweepView, int) {
	for i := range st.view.Seats {
		s := &st.view.Seats[i]
		if s.ID != seat || seat == st.me {
			continue
		}
		for j := range s.Hand.Cards {
			if sw, x, ok := st.seenWipeCastable(seat, &s.Hand.Cards[j]); ok {
				return sw, x
			}
		}
	}
	// #9263: and one its grant lets it cast from exile (seen_exile.go).
	plays := st.seenExilePlays(seat, exileByNextTurn)
	for j := range plays {
		if sw, x, ok := st.seenWipeCastable(seat, &plays[j]); ok {
			return sw, x
		}
	}
	return nil, 0
}

// seenWipeCastable reports whether c, a card in seat's hand, is a wipe
// the bot's seat has been shown and that seat's mana pays for on its
// turn, with its sweep and the X left over.
func (st *state) seenWipeCastable(seat string, c *protocol.CardView) (*protocol.SweepView, int, bool) {
	if !c.KnownByYou || c.Name == "" || c.ManaCost == "" || c.Purpose == nil || c.Purpose.Sweep == nil {
		return nil, 0, false
	}
	total, need := minManaNeeds(c.ManaCost)
	mana := st.manaSourcesOf(seat)
	if total > mana {
		return nil, 0, false
	}
	for color, n := range need {
		if st.openSourcesOf(seat, color) < n {
			return nil, 0, false
		}
	}
	return c.Purpose.Sweep, mana - total, true
}

// minManaNeeds is the least mana a cost can be paid with, and the
// coloured mana in it: a hybrid or Phyrexian symbol counts one mana of
// any colour, and X counts zero.
func minManaNeeds(cost string) (int, map[string]int) {
	total := 0
	need := map[string]int{}
	for _, sym := range manaSymbols(cost) {
		if n, err := strconv.Atoi(sym); err == nil {
			total += n
			continue
		}
		switch sym {
		case "X", "Y", "Z":
		case "W", "U", "B", "R", "G":
			total++
			need[sym]++
		default:
			total++
		}
	}
	return total, need
}

// seenWipeHoldChance is the shield hold's chance that opponent o casts a
// wipe before the bot's next turn, under ShieldHoldReadsSeenWipe:
// seenWipeShare for a castable wipe seen in its hand, else holdWipeChance
// when the cards of its hand the bot has not seen to be something else
// still number holdWipeHand, else zero.
func (st *state) seenWipeHoldChance(o *SeatEval) float64 {
	if o == nil || o.Eliminated {
		return 0
	}
	if sw, _ := st.seenWipe(o.ID); sw != nil {
		return seenWipeShare
	}
	unseen := o.Hand
	for i := range st.view.Seats {
		s := &st.view.Seats[i]
		if s.ID != o.ID {
			continue
		}
		for j := range s.Hand.Cards {
			if s.Hand.Cards[j].KnownByYou && s.Hand.Cards[j].Name != "" {
				unseen--
			}
		}
	}
	if unseen >= holdWipeHand {
		return holdWipeChance
	}
	return 0
}

// seenWipeCastCost is what casting permanent card loses to a wipe the
// bot has seen in an opponent's hand (CastReadsSeenWipe): seenWipeShare
// of its board value times the share the sweep removes, the largest over
// the opponents. Zero for a spell that is no permanent, a land, and with
// the switch off.
func (p *Policy) seenWipeCastCost(st *state, card *protocol.CardView) float64 {
	if !p.cfg.CastReadsSeenWipe || card == nil || isLand(card) || !isPermanentSpell(card) {
		return 0
	}
	body := *card
	body.Controller = st.me
	worth := st.permanentValue(&body)
	if worth <= 0 {
		return 0
	}
	most := 0.0
	for _, o := range st.opps {
		if o == nil || o.Eliminated {
			continue
		}
		sw, x := st.seenWipe(o.ID)
		if sw == nil {
			continue
		}
		most = max(most, seenWipeShare*st.sweepRemoves(&body, sw, o.ID, x)*worth)
	}
	return most
}
