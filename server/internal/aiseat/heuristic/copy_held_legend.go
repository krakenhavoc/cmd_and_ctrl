package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// copy_held_legend.go is Config.CastCopiesReadLegends (#7575): a cast that
// makes a token copy of its target gains nothing from a legend the bot
// already controls.
//
// Stolen Identity ("Create a token that's a copy of target artifact or
// creature. Cipher") declared nothing for its target, so cardTargetValue
// priced an opposing pick as removed. On data56's seed 7710001 its cipher
// copies took an opponent's Black Widow, Daring Operative twice while the
// bot had a Black Widow token: two, and the legend rule (CR 704.5j) put one
// into the graveyard each time, with four other creatures on offer.
//
// The card now declares the copy (TargetPurpose.MakesTokenCopy), and a pick
// copiesKept (copy_opposing_pick.go, #7256) keeps none of is worth only
// what is left when one of the two has gone:
//
//   - the new copy over the one the bot has, when that one is worse: it is
//     shrunk, held down by a restriction, or frozen;
//   - the copy's declared enters effect, and what the bot's own
//     creature-enter rows pay for it;
//   - the death of the one that goes, by its own dies rows and the bot's.
//
// Such a pick is priced by its purpose, so the cast has no mana-value proxy
// left either: with only that legend to copy, the card is kept. Every other
// pick of the cast keeps its price, as if nothing were declared. A cipher
// copy is a cast (CR 702.99a), so valueOfCast prices both.
//
// A copy "except it isn't legendary" (Quantum Misalignment) does not
// declare it: the legend rule leaves that copy alone.

// heldLegendCopy reports whether e makes a token copy of pick t and t is a
// legend the bot already controls, itself included.
func (p *Policy) heldLegendCopy(st *state, t targetRef, e *protocol.TargetPurposeView) bool {
	if !p.cfg.CastCopiesReadLegends || e == nil || !e.MakesTokenCopy || t.Kind == "player" {
		return false
	}
	c := st.bf[t.ID]
	return c != nil && st.copiesKept(c, 1) == 0
}

// copyEntry is e, or nil when it only says that the cast copies its pick
// and the legend rule does not take the copy: the pick is then priced as
// one with no entry.
func (p *Policy) copyEntry(st *state, t targetRef, e *protocol.TargetPurposeView) *protocol.TargetPurposeView {
	if e != nil && e.MakesTokenCopy && !p.heldLegendCopy(st, t, e) {
		return nil
	}
	return e
}

// heldLegendCopyValue prices one pick heldLegendCopy reports. False for any
// other.
func (p *Policy) heldLegendCopyValue(st *state, t targetRef, e *protocol.TargetPurposeView) (float64, bool) {
	if !p.heldLegendCopy(st, t, e) {
		return 0, false
	}
	c := st.bf[t.ID]
	v := max(0, p.legendUpgrade(st, c))
	v += p.entersValue(st, c, cardPurpose(c)) + p.enterRemovalValue(st, entersRemoves(c))
	if !isCreature(c) {
		return v, true
	}
	v += st.creatureEnterPayoff(p.cfg)
	// The one that goes is a creature of the bot's that dies.
	spare := copyBody(c)
	spare.InstanceID, spare.Controller = "", st.me
	v += p.myDeathValue(st, &spare) + st.selfDiesTokens(&spare)
	for i := range spare.AbilityRows {
		if r := &spare.AbilityRows[i]; r.Kind == "triggered" && r.Purpose != nil && r.Purpose.Fires == "self_dies" {
			v += p.deathRowValue(st, r.Purpose)
		}
	}
	return v, true
}

// legendUpgrade is how much better a new copy of c is than the best
// permanent of that name the bot controls. Both are read as untapped and
// ready, unless the bot's own will not untap. A restriction only one of the
// two has was put on it, and a copy does not have it (CR 707.2). The view
// carries what c is now, so an opponent's pumped legend is over-priced a
// little.
func (p *Policy) legendUpgrade(st *state, c *protocol.CardView) float64 {
	best, found := 0.0, false
	for _, b := range st.bfCards() {
		if b.Controller != st.me || b.Name != c.Name || !isLegendaryLine(b.TypeLine) {
			continue
		}
		body := copyBody(c)
		body.Controller = st.me
		body.Restrictions = nil
		for _, r := range c.Restrictions {
			if slices.Contains(b.Restrictions, r) {
				body.Restrictions = append(body.Restrictions, r)
			}
		}
		fresh := 0.0
		if !isCreature(&body) || body.Toughness > 0 {
			fresh = st.w.permanentValue(p.planeswalkerBody(&body))
		}
		kept := *b
		kept.SummoningSick = false
		kept.Tapped = WontUntap(b)
		if d := fresh - st.w.permanentValue(&kept); !found || d < best {
			best, found = d, true
		}
	}
	return best
}
