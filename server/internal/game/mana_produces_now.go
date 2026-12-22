package game

import (
	"strconv"
	"strings"

	"github.com/google/uuid"
)

// mana_produces_now.go — #7249: what a computed mana ability adds now.
//
// A row whose output is computed (ProducedFunc, ProducedAmount, a
// derivation, ProducedForPaid) publishes no `produced` string: the Tron
// lands, Gaea's Cradle and Cabal Coffers carry only a label. A reader
// without a game handle (the bot's turn planner, its land search) then
// sees a land that makes nothing. ManaAbilityProducesLocked renders the
// output the activation would add now through manaAbilitySlotsLocked,
// the reader the activation, the auto-tapper and CR 106.7's "could
// produce" share, so the published answer and the real one cannot
// disagree.

// ManaAbilityProducesLocked is the mana `ab` would add if activated now
// by playerID with cardID as its source, in the `produced` grammar
// ("{C}{C}{C}", "{B}{B}", "{W|U}"). "" for a row with a fixed output
// (its Produced already says it), for one that adds nothing now, and
// for one whose slots can't be read. An ability whose output turns on
// its payment is asked with the largest payment it could make, as CR
// 106.7's reader asks it. Read-only. Caller must hold g.mu.
func ManaAbilityProducesLocked(g *Game, playerID, cardID uuid.UUID, ab ManaAbilityShape) string {
	if g == nil || !ab.ComputesOutput() {
		return ""
	}
	slots, err := manaAbilitySlotsLocked(g, playerID, cardID, &ab, g.maxManaPaymentLocked(playerID, cardID, &ab))
	if err != nil {
		return ""
	}
	return producedString(slots)
}

// ComputesOutput reports whether the row's output is computed at
// activation rather than declared in Produced.
func (ab ManaAbilityShape) ComputesOutput() bool {
	return ab.ProducedFunc != nil || ab.DerivedMatch != nil || ab.ProducedForPaid != nil
}

// producedString writes slots back in the grammar ParseProducedMana
// reads: one brace per slot, options joined by "|", a one-colour amount
// as the option's count ("{W3|U3}") and a different-colours pick as
// ":N".
func producedString(slots []ProducedManaEntry) string {
	var b strings.Builder
	for _, s := range slots {
		if len(s.Options) == 0 {
			continue
		}
		b.WriteByte('{')
		for i, o := range s.Options {
			if i > 0 {
				b.WriteByte('|')
			}
			b.WriteString(o)
			if n := s.Amounts[o]; n > 1 {
				b.WriteString(strconv.Itoa(n))
			}
		}
		if s.DifferentColors() {
			b.WriteByte(':')
			b.WriteString(strconv.Itoa(s.Distinct))
		}
		b.WriteByte('}')
	}
	return b.String()
}
