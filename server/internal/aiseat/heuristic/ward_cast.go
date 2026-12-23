package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// ward_cast.go is Config.CastReadsWard (#7275, #3615 judged27): a cast
// whose pick is an opponent's permanent with a ward the bot cannot pay
// once the spell is paid for is countered by that ward (CR 702.21a), so
// the card is lost for nothing.
//
// Config.PriceUnpaidWard (ward_targets.go, #6896) reads ward only for the
// bot's own trigger's pick. In judged27's `judged-6ecc1b17-1291-s0` (seed
// 286809, round 7) the bot had Island and Mind Stone untapped and cast
// Pongify ({U}) at Hulking Raptor, ward {2}: one mana was left, so the
// ward countered it. The same reader decides here, with the spell's mana
// (moveManaCost) spent first and, for a ward that asks for a discard, the
// cast card gone from the hand.

// wardCountered is what a cast its target's ward counters is worth: below
// passing, as a cast that does nothing.
const wardCountered = tapsNoneDeclined

// castWardCountered reports whether cast m picks an opposing permanent
// whose ward the bot cannot pay after paying for m.
func (p *Policy) castWardCountered(st *state, m legal.Move, cp castParams, targets []targetRef) bool {
	if !p.cfg.CastReadsWard || st.seat == nil || len(targets) == 0 {
		return false
	}
	spent := st.moveManaCost(m)
	cards := 0
	for _, h := range st.seat.Hand.Cards {
		if h.InstanceID == cp.InstanceID {
			cards = 1
			break
		}
	}
	for _, t := range targets {
		if t.Kind == "player" {
			continue
		}
		if st.wardUnpayableAfter(st.bf[t.ID], p.cfg.FaceDownWard, spent, cards) {
			return true
		}
	}
	return false
}
