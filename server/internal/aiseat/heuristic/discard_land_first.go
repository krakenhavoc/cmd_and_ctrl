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
// its last land and then made Lord Windgrace's +2 with Icetill Explorer
// out, which plays the discarded land from the graveyard
// (judged-364bb9b5-729-s3).
//
// The rule asks for a loyalty ability that adds loyalty and costs no
// mana, declares one discard and at least one draw, and clears the pass
// threshold, in a window whose decision is the land drop. The card the
// bot would discard (discardKeepPrice) must be a land that a permanent of
// the bot's lets it play from its graveyard, so the drop is still there
// afterwards. A land the bot does not need at all is LandLootBeforeDrop's
// (land_loot.go).
func (p *Policy) discardLandBeforeDrop(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.DiscardLandBeforeDrop || !st.sorcerySpeed || !st.myTurn || st.seat == nil ||
		d.Index < 0 || d.Index >= len(moves) || moves[d.Index].Kind != legal.KindLand || len(st.generalVals) != len(moves) {
		return d, false
	}
	pick := st.likelyDiscard(p.cfg)
	if pick == nil || !isLand(pick) || !st.replaysLand(pick) {
		return d, false
	}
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
		best, bestVal = i, st.generalVals[i]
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
// Force: "Play a Forest from your graveyard"). Not while a permanent of the
// bot's exiles what it discards.
func (st *state) replaysLand(c *protocol.CardView) bool {
	if st.exilesDiscards() != "" {
		return false
	}
	for _, b := range st.bfCards() {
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
