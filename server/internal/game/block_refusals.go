package game

import (
	"errors"

	"github.com/google/uuid"
)

// block_refusals.go — #3898: why a creature can't block an attacker,
// asked ahead of the click.
//
// The client declares blockers on the board: click your creature, then
// the attacker it blocks. While a creature is selected, the attackers it
// can't block are drawn unclickable with the reason on hover, and an
// attacker that takes more than one blocker (menace) collects a second
// one before anything is sent. Both answers are the verb's own: each
// pairing is put through the same validator DeclareBlockers runs
// (checkBlockDeclarationLocked), on top of the declaration as it stands,
// so the board never greys an attacker the engine would accept or offers
// one it would refuse (ADR 0045 §3, ADR 0105 §1).

// LoneBlockRefusal is one attacker a creature could not block on its
// own right now, and why.
type LoneBlockRefusal struct {
	Attacker uuid.UUID
	Reason   BlockReason
	// Sentence is the refusal's player-facing sentence, addressed to the
	// blocker's controller (BlockRefusedError.Sentence).
	Sentence string
}

// LoneBlockRefusalsForEffect lists, for every creature a defending
// player who is still declaring could put into the declaration — one
// that may block now (BlockerEligible) or one already blocking, which a
// click may re-point — each attacker that player defends against that
// the creature could not be declared blocking ALONE, with the
// validator's reason. A lone block on a menace attacker is refused
// with too_few_blockers: the client reads that, with the attacker's
// MinBlockersForEffect, as "pick another blocker too".
//
// A creature that blocks something and has no room for more LEAVES that
// block when it takes another. If the attacker it leaves would be left
// with too few blockers, the client takes that attacker's other
// blockers out before it sends the new block (lib/blockPick.ts), so the
// new block is judged as if they were out (#9652). Otherwise every
// attacker would read too_few_blockers for the block being left, and a
// creature could never be moved off a menace attacker.
//
// Pairings the declaration already holds are skipped (clicking one
// takes the block back), and so is anything face down: a refusal's
// sentence names both creatures. Empty outside declare_blockers.
//
// Caller must hold g.mu (read or write) with fresh layers. Reads only.
func (g *Game) LoneBlockRefusalsForEffect() map[uuid.UUID][]LoneBlockRefusal {
	if g.Battlefield == nil || g.Turn.Step != StepDeclareBlockers {
		return nil
	}
	var out map[uuid.UUID][]LoneBlockRefusal
	base := g.currentBlockAssignmentLocked()
	cache := blockReachCache{}
	for _, s := range g.Seats {
		if s == nil || s.Eliminated || g.BlockDeclarationStatusLocked(s.ID) != BlockDeclarationPending {
			continue
		}
		var attackers []*Card
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			if c.AttackingTarget == uuid.Nil || c.FaceDown {
				continue
			}
			if g.defendsAgainstLocked(c, s.ID) {
				attackers = append(attackers, c)
			}
		}
		if len(attackers) == 0 {
			continue
		}
		for i := range g.Battlefield.Cards {
			b := &g.Battlefield.Cards[i]
			if b.FaceDown || b.Controller != s.ID || !b.IsCreature() {
				continue
			}
			if !g.blockerEligibleLocked(b, s.ID) && len(b.BlockedAttackers()) == 0 {
				continue
			}
			from, reach := base, cache
			if left := g.withoutShortBlocksLeftBy(base, b); left != nil {
				// The memo is of reach(base), so another base has its own.
				from, reach = left, blockReachCache{}
			}
			for _, atk := range attackers {
				if base.has(b.InstanceID, atk.InstanceID) {
					continue
				}
				decls := []BlockDeclaration{{Blocker: b.InstanceID, Attacker: atk.InstanceID}}
				err := g.checkBlockDeclarationCachedLocked(from, decls, reach)
				var refused *BlockRefusedError
				if err == nil || !errors.As(err, &refused) {
					continue
				}
				if out == nil {
					out = map[uuid.UUID][]LoneBlockRefusal{}
				}
				out[b.InstanceID] = append(out[b.InstanceID], LoneBlockRefusal{
					Attacker: atk.InstanceID,
					Reason:   refused.Reason,
					Sentence: refused.Sentence(s.ID),
				})
			}
		}
	}
	return out
}

// withoutShortBlocksLeftBy is `base` with each block taken out that
// would be left with too few blockers if `b` moved to another attacker
// (CR 509.1b), or nil when a move leaves none: `b` blocks nothing, can
// block more than one attacker (it adds, it doesn't move), or leaves
// enough behind.
//
// Caller must hold g.mu with fresh layers. Reads only.
func (g *Game) withoutShortBlocksLeftBy(base blockAssignment, b *Card) blockAssignment {
	if BlockCapacity(b) != 1 || len(base[b.InstanceID]) == 0 {
		return nil
	}
	var out blockAssignment
	counts := base.blockerCounts()
	for _, atkID := range base[b.InstanceID] {
		n := counts[atkID] - 1
		min, _ := g.blockerBoundsLocked(findBattlefieldCard(g, atkID))
		if n <= 0 || n >= min {
			continue
		}
		if out == nil {
			out = base.clone()
		}
		for id, atks := range out {
			var kept []uuid.UUID
			for _, a := range atks {
				if a != atkID {
					kept = append(kept, a)
				}
			}
			if len(kept) == 0 {
				delete(out, id)
			} else {
				out[id] = kept
			}
		}
	}
	return out
}

// MinBlockersForEffect is the fewest creatures that may block
// `attacker` (CR 509.1b): 2 for menace, more for a rule that says so,
// while a player who may block it is still declaring blockers;
// 0 when there is no minimum, or no declaration it could matter to.
// The client reads it to know how many blockers a group needs before it
// is sent, and which blocks go with a blocker taken back out of one.
//
// Caller must hold g.mu (read or write) with fresh layers.
func (g *Game) MinBlockersForEffect(attacker *Card) int {
	if attacker == nil || attacker.AttackingTarget == uuid.Nil || g.Turn.Step != StepDeclareBlockers {
		return 0
	}
	if g.defendingPlayerForAttackerLocked(attacker) == uuid.Nil || g.blockDeclarationCompleteForAttackerLocked(attacker) {
		return 0
	}
	min, _ := g.blockerBoundsLocked(attacker)
	return min
}
