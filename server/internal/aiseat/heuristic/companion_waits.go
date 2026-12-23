package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// companion_waits.go is #6768's Config.CompanionWaits: the companion is
// taken with mana nothing else wants, into a hand with room for it.
//
// valueOfCompanion (moves.go, ADR 0172 §7) prices {3} for the companion
// (CR 702.139a) as a card drawn, meant for "mana it would otherwise leave
// unused". The companion waits outside the game, so taking it a turn
// later loses nothing. Three things broke that:
//
//   - The hold (holdup.go) charges a special action the cost on its
//     card's row (hold_specials.go), but looked for the card on the
//     battlefield, in hand, graveyard, exile, library and sideboard. The
//     companion is in none of them (PlayerView.Companion), so its {3}
//     read as unknown and the hold never weighed it: with three lands
//     open the bot held Go for the Throat at Questing Beast (+15.60) and
//     spent all three on Jegantha (judged-15cb6502-1068-s3).
//   - Its flat price (+1.80 for Jegantha) outranked a cheap ramp cast
//     (Arcane Signet and Nature's Lore, +0.80 each), so on three lands
//     the turn's mana went to a card castable two turns later
//     (judged-89d511f4-598-s1).
//   - Taken on turn 3 into a full hand it is an eighth card, and the
//     cleanup discards one the same turn: Path to Exile went to make room
//     for Jegantha (judged-42eb26f1-395-s0, B 11009). Two keep floors
//     for removal at that discard measured worse (#6768); the discard was
//     owed only because of the {3}.

// companionYieldGap is how far below a cast it can't be paid beside the
// companion is priced.
const companionYieldGap = 0.05

// companionCard is the bot's own companion with this instance ID while it
// waits outside the game, or nil.
func (st *state) companionCard(id string) *protocol.CardView {
	if st.seat == nil || id == "" {
		return nil
	}
	if c := st.seat.Companion; c != nil && c.InstanceID == id {
		return c
	}
	for i := range st.seat.Companions {
		if st.seat.Companions[i].InstanceID == id {
			return &st.seat.Companions[i]
		}
	}
	return nil
}

// companionWait reprices moves[i], priced v, when it takes the bot's
// companion and should wait: the new price, the reason's suffix, and
// true. Into a hand with no room it is worth nothing this turn; beside a
// cast that clears the window's bar and that the open mana can't pay for
// as well, it is priced just below that cast.
func (p *Policy) companionWait(st *state, moves []legal.Move, i int, v, threshold float64) (float64, string, bool) {
	if !p.cfg.CompanionWaits || moves[i].Kind != legal.KindSpecialAction {
		return 0, "", false
	}
	if decode[specialActionParams](moves[i].Params).Kind != "companion" {
		return 0, "", false
	}
	cost, ok := st.specialActionCost(moves[i])
	if !ok || cost.total() == 0 {
		return 0, "", false
	}
	open := len(st.manaAvailable(p.manaModel(st)))
	rival, rivalVal, beside := "", 0.0, false
	for j := range moves {
		if moves[j].Kind != legal.KindCast {
			continue
		}
		cp := decode[castParams](moves[j].Params)
		card := castFaceOf(st.castSource(cp.InstanceID), cp.Face)
		if card == nil {
			continue
		}
		cc, ok := st.planCastCost(moves[j], card, cp)
		if !ok {
			continue
		}
		cv, _ := p.valueOf(st, moves[j])
		if cv <= threshold {
			continue
		}
		if cc.total()+cost.total() <= open {
			beside = beside || st.mine[cp.InstanceID] != nil
			continue
		}
		if cv > rivalVal {
			rival, rivalVal = card.Name, cv
		}
	}
	if !st.roomForCompanion(p.cfg, beside) {
		return 0, " (waits: the cleanup would discard for it)", true
	}
	if rival == "" || v < rivalVal {
		return 0, "", false
	}
	return rivalVal - companionYieldGap, fmt.Sprintf(" (after %s, which the mana can't pay beside it)", rival), true
}

// roomForCompanion reports whether the bot can take one more card into
// hand this turn without a cleanup discard it would mind: the hand stays
// within its maximum size after the turn's land drop and a hand card the
// leftover mana casts (beside), or it holds a surplus land
// (surplus_land.go) to give up instead.
func (st *state) roomForCompanion(cfg Config, beside bool) bool {
	if st.seat == nil || st.seat.MaxHandSize < 0 {
		return true
	}
	hand := st.seatHand()
	after := len(hand) + 1
	if beside {
		after--
	}
	drop, surplus := false, false
	sources := st.manaSources()
	for i := range hand {
		if !isLand(&hand[i]) {
			continue
		}
		drop = true
		surplus = surplus || sources >= cfg.RampWantCap || st.landsCoverCap(cfg, &hand[i], sources)
	}
	if drop && st.seat.LandsPlayedThisTurn < st.seat.LandDropsPerTurn {
		after--
	}
	return after <= st.seat.MaxHandSize || surplus
}
