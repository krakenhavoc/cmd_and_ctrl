package heuristic

import (
	"fmt"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// discard_land_first.go is Config.DiscardLandBeforeDrop (#6765): a free
// "discard a card, then draw" ability goes before the turn's land drop
// when the land is what it would discard and the drop is worth less than
// the card.
//
// The land drop outranks every loyalty ability, so jund-landfall played
// its last land and then made Lord Windgrace's +2 with an empty hand, one
// card where the land discarded draws two (judged-17abae7f-2057-s0 at
// eleven sources, judged-54012eb0-1554-s2 at eight), or with Icetill
// Explorer out, which plays the discarded land from the graveyard
// (judged-364bb9b5-729-s3).
//
// The rule asks for a loyalty ability that adds loyalty and costs no
// mana, declares one discard and at least one draw, and clears the pass
// threshold, in a window whose decision is the land drop. The card the
// bot would discard (discardKeepPrice) must be a land, and either
//
//   - a permanent of the bot's plays lands from its graveyard, so the
//     drop is still there afterwards; or
//   - the row draws one more for a land, and the drop buys nothing: the
//     land is the only one in hand, the bot has RampWantCap mana sources
//     or more, no card it holds or commands needs another, and no
//     landfall payoff is waiting for it.
//
// In the second case the bot may end the turn with no land played, which
// is the trade; in every other hand the land is still played first.
func (p *Policy) discardLandBeforeDrop(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.DiscardLandBeforeDrop || !st.sorcerySpeed || !st.myTurn || st.seat == nil ||
		d.Index < 0 || d.Index >= len(moves) || moves[d.Index].Kind != legal.KindLand || len(st.generalVals) != len(moves) {
		return d, false
	}
	pick := st.likelyDiscard(p.cfg)
	if pick == nil || !isLand(pick) {
		return d, false
	}
	replay := st.replaysLand(pick)
	spare := p.landDropSpare(st, pick)
	best, bestVal := -1, p.cfg.PassThreshold
	for i, m := range moves {
		if st.generalVals[i] <= bestVal || m.Cost == nil || m.Cost.Loyalty <= 0 || !st.loyaltyNoMana(m) {
			continue
		}
		cp := decode[activateParams](m.Params)
		row := rowAt(st.bf[cp.SourceCardID], cp.AbilityIndex)
		if row == nil || row.Purpose == nil || row.Purpose.Discards != 1 || row.Purpose.Draws < 1 {
			continue
		}
		if replay || spare && drawsMoreForLand(row) {
			best, bestVal = i, st.generalVals[i]
		}
	}
	if best < 0 {
		return d, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("discard %s before the land drop (+%.2f)", pick.Name, bestVal)}, true
}

// replayedLandKeep is what a land in hand is worth keeping when the bot
// may play it from its graveyard: next to nothing, only the chance that
// the permission leaves first.
const replayedLandKeep = 0.05

// keepFromDiscard is what keeping hand card c is worth against a
// discard: handKeepValue, but replayedLandKeep for a land the bot may
// play from its graveyard.
func (st *state) keepFromDiscard(cfg Config, c *protocol.CardView) float64 {
	if cfg.DiscardLandBeforeDrop && c != nil && isLand(c) && st.replaysLand(c) {
		return replayedLandKeep
	}
	return st.handKeepValue(cfg, c)
}

// likelyDiscard is the hand card the bot would discard to an effect: the
// one discardKeepPrice prices lowest. Nil with an empty hand.
func (st *state) likelyDiscard(cfg Config) *protocol.CardView {
	var pick *protocol.CardView
	low := 0.0
	hand := st.seatHand()
	for i := range hand {
		if v := st.discardKeepPrice(cfg, hand[i].InstanceID); pick == nil || v < low {
			pick, low = &hand[i], v
		}
	}
	return pick
}

// replaysLand reports whether a permanent of the bot's lets it play land c
// from its graveyard, read from the static row's label (Icetill Explorer,
// Crucible of Worlds: "Play a land from your graveyard"; Titania, Nature's
// Force: "Play a Forest from your graveyard").
func (st *state) replaysLand(c *protocol.CardView) bool {
	for _, b := range st.bf {
		if b.Controller != st.me {
			continue
		}
		for i := range b.AbilityRows {
			r := &b.AbilityRows[i]
			if r.Kind != "static" {
				continue
			}
			l := strings.ToLower(strings.TrimSuffix(r.Label, "."))
			what, ok := strings.CutSuffix(l, " from your graveyard")
			if !ok {
				continue
			}
			if what = strings.TrimPrefix(what, "you may "); strings.HasPrefix(what, "play ") {
				f := strings.Fields(what)
				last := strings.TrimSuffix(f[len(f)-1], "s")
				if len(f) <= 3 && (last == "land" || hasSubtypeWord(c, last)) {
					return true
				}
			}
		}
	}
	return false
}

// drawsMoreForLand reports whether the row's label draws an additional
// card for a discarded land (Lord Windgrace's +2).
func drawsMoreForLand(row *protocol.ActivatedAbilityView) bool {
	l := strings.ToLower(row.Label)
	return strings.Contains(l, "land card is discarded") && strings.Contains(l, "draw an additional card")
}

// landDropSpare reports that playing land c, the only land in hand, buys
// the bot nothing: RampWantCap sources or more without it, every spell in
// hand and in the command zone (its tax included) within them, no play
// this turn it alone pays for, and no landfall payoff on the battlefield.
func (p *Policy) landDropSpare(st *state, c *protocol.CardView) bool {
	sources := st.manaSources()
	if sources < p.cfg.RampWantCap || st.handShortOfMana(sources) || st.landfallPayoff(p.cfg) > 0 || p.landBuysPlay(st, c) {
		return false
	}
	hand := st.seatHand()
	for i := range hand {
		if isLand(&hand[i]) && hand[i].InstanceID != c.InstanceID {
			return false
		}
	}
	for i := range st.seat.Command.Cards {
		cmd := &st.seat.Command.Cards[i]
		if manaValue(cmd.ManaCost, 0)+2*st.seat.CommanderCasts[cmd.InstanceID] > sources {
			return false
		}
	}
	return true
}
