package heuristic

import (
	"reflect"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// discard_twin.go is Config.DiscardKeepsCheaperTwin (#9669): an instant or a
// sorcery that does what another one in the hand does, for less, is not
// the one to discard.
//
// handKeepValue prices an instant or a sorcery at DiscardSpellPerMana a
// mana, so of two spells with the same effect the cheaper one is worth
// less to keep. Under Necrogoyf's upkeep discard (bot275, seed 27510020
// turn 6) the bot held Lightning Bolt and Lightning Strike, both "3 damage
// to any target", and discarded the Bolt, kept at 1.50 to the Strike's
// 2.50. In seed 27510003's turn 3 cleanup it discarded Infernal Grasp, an
// instant, and kept Withering Torment, a sorcery that declares the same
// removal for a mana more.
//
// With the switch on, a nonland hand card c that is a cheaper twin of
// another hand card h keeps at least h's keep value plus twinKeepEdge. c is
// h's cheaper twin when both are instants or sorceries, both declare the
// same purpose (the whole PurposeView, so the same damage, the same
// answer, the same life paid), neither has {X} in its cost, c's coloured
// pips are no more than h's colour by colour, c is no slower (an instant
// is never the twin of a sorcery), and c is cheaper or faster. The card
// that is worse in every way the bot can read is the one that goes.
//
// Only declared purposes are compared, never names: two cards whose
// purposes differ in any field are not twins, and a card that declares
// nothing has no twin.

// twinKeepEdge is what a cheaper twin keeps above the card it beats: enough
// to break the tie, not to reorder it against any other card.
const twinKeepEdge = 0.10

// cheaperTwinKeep is v, c's keep value, raised to the keep value of the
// dearest hand card c is a cheaper twin of, plus twinKeepEdge (see the file
// comment). v with the switch off or with no such card.
func (st *state) cheaperTwinKeep(cfg Config, c *protocol.CardView, v float64) float64 {
	if !cfg.DiscardKeepsCheaperTwin || c == nil || c.Purpose == nil {
		return v
	}
	hand := st.seatHand()
	in := false
	for i := range hand {
		if hand[i].InstanceID == c.InstanceID {
			in = true
			break
		}
	}
	if !in {
		return v
	}
	return st.twinRaise(cfg, c, v, st.manaSources(), 0)
}

// twinMaxDepth bounds twinRaise's chain of better twins: Mana Drain over
// Counterspell over Force of Negation is two links.
const twinMaxDepth = 3

// twinRaise is cheaperTwinKeep's loop: v raised past every hand card c is
// a better twin of. With Config.DiscardTwinCountsRefund (#9983) the card c
// beats keeps what that card keeps after its own twins, so a chain of
// better twins keeps its order; off, it is that card's flat keep value.
func (st *state) twinRaise(cfg Config, c *protocol.CardView, v float64, sources, depth int) float64 {
	hand := st.seatHand()
	refund := cfg.DiscardTwinCountsRefund
	for i := range hand {
		h := &hand[i]
		if h.InstanceID == c.InstanceID || !betterTwin(c, h, refund) {
			continue
		}
		hv := st.spellKeepValue(cfg, h, sources, "") * st.colorGapKeep(cfg, h)
		if refund && depth < twinMaxDepth {
			hv = st.twinRaise(cfg, h, hv, sources, depth+1)
		}
		v = max(v, hv+twinKeepEdge)
	}
	return v
}

// betterTwin reports whether c does what h does for less (see the file
// comment). With refund (Config.DiscardTwinCountsRefund, #9983) a
// counterspell's refund (Purpose.CounterRefundsMana) is read too: the two
// purposes are compared without it, c must refund if h does, and a refund
// h lacks makes c the better card at the same cost and speed. Mana Drain
// is the better twin of Counterspell and of Force of Negation.
func betterTwin(c, h *protocol.CardView, refund bool) bool {
	if c == nil || h == nil || c.Purpose == nil || h.Purpose == nil ||
		isLand(c) || isLand(h) || isPermanentSpell(c) || isPermanentSpell(h) ||
		strings.Contains(c.ManaCost, "{X}") || strings.Contains(h.ManaCost, "{X}") {
		return false
	}
	cInstant, hInstant := isInstantCard(c), isInstantCard(h)
	if !cInstant && hInstant {
		return false
	}
	cmv, hmv := manaValue(c.ManaCost, 0), manaValue(h.ManaCost, 0)
	if cmv > hmv {
		return false
	}
	better := cmv < hmv || cInstant && !hInstant
	hp := colorPips(h.ManaCost)
	for k, n := range colorPips(c.ManaCost) {
		if n > hp[k] {
			return false
		}
	}
	if !refund {
		return better && reflect.DeepEqual(*c.Purpose, *h.Purpose)
	}
	cp, hpv := *c.Purpose, *h.Purpose
	if hpv.CounterRefundsMana && !cp.CounterRefundsMana {
		return false
	}
	better = better || cp.CounterRefundsMana && !hpv.CounterRefundsMana
	cp.CounterRefundsMana, hpv.CounterRefundsMana = false, false
	return better && reflect.DeepEqual(cp, hpv)
}

// isInstantCard reports whether c's type line says it is an instant.
func isInstantCard(c *protocol.CardView) bool {
	return strings.Contains(strings.ToLower(c.TypeLine), "instant")
}
