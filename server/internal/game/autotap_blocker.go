package game

import "github.com/google/uuid"

// autotap_blocker.go is #7562's exception (the owners' decision of
// 2026-12-23; ADR 0136): the auto-tapper sacrifices an Eldrazi Spawn or
// Scion before a Treasure or a Gold, but not when its controller needs a
// blocker more. That is read from the visible board alone. The body is
// kept, and the Treasure cracked, when:
//
//  1. the body is untapped, so it could block;
//  2. sacrificing it would leave the controller fewer than
//     blockersKept other untapped creatures; and
//  3. the opponents' creatures threaten lethal or near-lethal before the
//     controller's next turn: their total power is within
//     blockerNearLethal of the controller's life, or one opponent's
//     commander's power is within blockerNearLethal of what is left of
//     the commander-damage limit against that commander.
//
// Every opponent's creature counts, tapped or summoning-sick ones too,
// because each opponent untaps and may attack before the controller's
// next turn; a creature with defender does not. Evasion, other blockers'
// sizes and tricks are not weighed: a player who wants the other order
// locks a source in the preview or pays by hand.

const (
	// blockersKept is how many untapped creatures must be left besides
	// the body for it not to count as needed: with two others or fewer it
	// is one of few.
	blockersKept = 3
	// blockerNearLethal is the margin, in life or commander damage, that
	// counts as near-lethal.
	blockerNearLethal = 5
)

// blockerThreatLocked reports whether the opponents' creatures threaten
// lethal or near-lethal against controller before its next turn (part 3
// above).
//
// Caller must hold g.mu.
func (g *Game) blockerThreatLocked(controller uuid.UUID) bool {
	p := g.playerByIDLocked(controller)
	if p == nil || g.Battlefield == nil {
		return false
	}
	total := 0
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller == controller || !c.IsCreature() || HasKeyword(c, "defender") {
			continue
		}
		if o := g.playerByIDLocked(c.Controller); o == nil || o.Eliminated {
			continue
		}
		pow := c.CurrentPower()
		if pow <= 0 {
			continue
		}
		total += pow
		if limit := g.Settings.CommanderDamage; c.IsCommander && limit > 0 &&
			pow+blockerNearLethal >= limit-p.CommanderDamage[c.InstanceID] {
			return true
		}
	}
	return total > 0 && total+blockerNearLethal >= p.Life
}

// spareBlockersLocked is how many untapped bodies controller can give up
// beside what `plan` already spends without needing one of them as a
// blocker: every one of them when nothing threatens it. A creature the
// plan taps or sacrifices blocks nothing, so it isn't counted as left.
//
// Caller must hold g.mu.
func (g *Game) spareBlockersLocked(controller uuid.UUID, plan tapPlan) int {
	return g.spareBlockersUnderLocked(controller, plan, g.blockerThreatLocked)
}

// spareBlockersUnderLocked is spareBlockersLocked with the threat read
// passed in.
//
// Caller must hold g.mu.
func (g *Game) spareBlockersUnderLocked(controller uuid.UUID, plan tapPlan, threat func(uuid.UUID) bool) int {
	untapped := 0
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller == controller && c.IsCreature() && !c.Tapped && !plan.hasCard(c.InstanceID) {
			untapped++
		}
	}
	if !threat(controller) {
		return untapped
	}
	return max(untapped-blockersKept, 0)
}
