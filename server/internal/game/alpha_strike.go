package game

import (
	"strings"

	"github.com/google/uuid"
)

// alpha_strike.go — alpha strike (Unfinity's Aardwolf's Advantage, S82
// gap7 f158, #6479). Alpha strike is in no edition of the Comprehensive
// Rules C2 pins; the card's own reminder text is the rule:
//
//	Alpha strike (A creature with alpha strike has first strike as long as
//	it's blocking or being blocked by a creature that comes after it
//	alphabetically.)
//
// First strike or not is decided once per combat, as the first combat damage
// step's participants are taken (CR 510.4, firstStrikeStepParticipantSetLocked),
// so alpha strike is read there and only there: a creature with the keyword
// that is in a combat pairing with a creature whose name sorts after its own
// joins that step, and it deals no damage in the regular one unless it has
// double strike (CR 702.7c). "Alphabetically" compares the two names as the
// layers give them, without regard to case; equal names are not after each
// other.

// alphaStrikesLocked reports whether c has alpha strike and, right now, is
// blocking or being blocked by a creature whose name comes after its own.
//
// Caller must hold g.mu.
func (g *Game) alphaStrikesLocked(c *Card) bool {
	if !HasKeyword(c, KeywordAlphaStrike) {
		return false
	}
	mine := alphaSortName(c)
	for i := range g.Battlefield.Cards {
		o := &g.Battlefield.Cards[i]
		if o.InstanceID == c.InstanceID || !o.IsCreature() {
			continue
		}
		paired := (c.AttackingTarget != uuid.Nil && o.IsBlockingAttacker(c.InstanceID)) ||
			(o.AttackingTarget != uuid.Nil && c.IsBlockingAttacker(o.InstanceID))
		if paired && alphaSortName(o) > mine {
			return true
		}
	}
	return false
}

// alphaSortName is the name a creature is ordered by: as the layers give it,
// lower-cased.
func alphaSortName(c *Card) string {
	return strings.ToLower(strings.TrimSpace(c.Effective().Name))
}
