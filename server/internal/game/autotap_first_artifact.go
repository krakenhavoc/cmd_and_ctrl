package game

import "github.com/google/uuid"

// autotap_first_artifact.go is #9681: a discount on "the first activated
// ability of an artifact you activate each turn" (Tezzeret, Betrayer of
// Flesh) pays for at most one activation in an auto-tap plan.
//
// The planner prices every source as the board stands, and with no
// artifact activated yet this turn each artifact's mana ability reads as
// the first. So one plan could take H.E.R.B.I.E., Lovable Robot's
// "{1}, {T}: Add one mana of any color" as free and tap Eye of Ojer Taq
// beside it. The executor then tapped the Eye first, the filter cost {1}
// again, and the payment was refused: the move list had offered a cast
// the engine would not take (#544).
//
// The rules: the discount applies to whichever artifact ability the
// player activates first (CR 601.2f prices each activation as it is
// made), and while paying for a spell the player activates mana
// abilities in an order of their choosing (CR 601.2g). So a plan may
// spend the discount once, on the ability it chooses, as long as that
// one is activated before any other artifact's. Three parts keep the
// probe and the payment in step:
//
//   - the ordinary gather offers at most one artifact source that the
//     discount makes free (firstArtifactGate). Any other one is left to
//     the costed pass, which leaves out that one's costed twin;
//   - the costed picker prices every mana ability as if another
//     artifact's went first (costedPriceBefore, autoTapCostedPrice). It
//     books no first-activation discount at all, and the executor pays
//     what the ability really owes, which can only be less;
//   - the executor records the plan's other artifact activations after
//     the free one (artifactNoteDeferral). It keeps the plan's order,
//     and the colour picks that rest on it, and the activation that took
//     the discount counts as the turn's first. That is the order the
//     player could have activated them in.
//
// A payment for an artifact's own ability (#9960) has that ability ahead
// of every mana ability it activates: the ability is announced and priced
// first (CR 602.2b, then CR 601.2f), and the mana abilities are activated
// while its cost is paid (CR 601.2g). So none of them is the turn's first
// artifact activation, whether the announced one was or not
// (artifactActivationsAheadLocked). The gather then offers no source free
// by the discount, the costed picker books each at its full price, and
// the executor pays each one at that price.
//
// Weaker than printed, never stronger: a plan that wants the discount on
// a cost it only reduces (a {3} filter at {1}), or on two filters at
// once, prices them in full, and the player can still click the abilities
// in the order they like.

// costedPriceBefore is how many artifact activations the costed picker
// assumes ahead of the one it prices (CostQuery.ArtifactActivationsBefore).
const costedPriceBefore = 1

// firstArtifactFreeLocked reports whether the mana ability `a` of `source`
// owes nothing only because it would be the payer's first artifact
// activation this turn: it charges mana, and priced as if another
// artifact's ability went first it owes some. The caller has already
// found it free as the board stands.
//
// Caller must hold g.mu (read or write).
func (g *Game) firstArtifactFreeLocked(controller uuid.UUID, source Card, a ManaAbilityShape, gate *ImposedSacrificeGate) bool {
	if !source.IsArtifact() || !g.manaAbilityChargesManaGatedLocked(controller, source, a, gate) {
		return false
	}
	priced, err := g.manaAbilityManaCostAfterLocked(controller, source, a, 1)
	return err != nil || !priced.Empty()
}

// artifactActivationsAheadLocked is how many artifact activations a
// payment under `spend` has ahead of every mana ability it activates
// (#9960): one when it pays for an activated ability of an artifact on
// the battlefield, the one announced, zero for every other payment. The
// source is read as the payment is made, before a cost that sacrifices
// it, as noteArtifactActivationLocked's caller reads it. A card cycled
// from a hand is not an artifact's ability on this reading, the same as
// the turn's record.
//
// Caller must hold g.mu (read or write).
func (g *Game) artifactActivationsAheadLocked(spend *ManaSpendContext) int {
	if spend == nil || spend.Purpose != SpendPurposeActivate || spend.Object == uuid.Nil {
		return 0
	}
	if g.isArtifactOnBattlefieldLocked(spend.Object) {
		return 1
	}
	return 0
}

// firstArtifactGate is one ordinary gather's record of the one artifact
// source the first-activation discount may make free (#9681).
type firstArtifactGate struct {
	// live is true while the payer has activated no artifact's ability
	// this turn. Nothing else is asked on a turn where they have.
	live bool
	// holder is the source already offered free by the discount.
	holder uuid.UUID
	// ahead is set when the payment is for an artifact's own ability
	// (#9960): the discount is not this payment's to spend, so the
	// ordinary gather offers no source free only by it.
	ahead bool
}

// newFirstArtifactGateLocked starts the record for a gather by
// `controller` paying under `spend` (nil for none). Caller must hold g.mu.
func (g *Game) newFirstArtifactGateLocked(controller uuid.UUID, spend *ManaSpendContext) firstArtifactGate {
	live := g.ArtifactActivationsThisTurn(controller) == 0
	if live && g.artifactActivationsAheadLocked(spend) > 0 {
		return firstArtifactGate{ahead: true}
	}
	return firstArtifactGate{live: live}
}

// refuses reports whether a gather must leave out the candidate `a` of
// `source`.
//
// In the ordinary gather (costed false) that is a candidate free only by
// the discount when another source has already taken it. The first such
// source becomes the holder. Its other abilities stay candidates, since a
// plan books one ability of a permanent at most.
//
// In the costed gather it is the holder's own costed twin: the first
// artifact source with a candidate the discount would make free, which
// the ordinary list already offers for nothing. Booked as a costed source
// it would only pay more, and it would stand in for the other copy: two
// Dimir Signets are one shape to the chain search, which tries them in one
// order only (costedShapeKey), so the copy the ordinary gather left out
// would never be tried in the chain beside a free first one.
//
// Caller must hold g.mu.
func (f *firstArtifactGate) refuses(g *Game, controller uuid.UUID, source Card, a *ManaAbilityShape, gate *ImposedSacrificeGate, costed bool) bool {
	if f.ahead {
		// #9960: every such source goes to the costed pass, which prices
		// it as not the first.
		return !costed && source.IsArtifact() && g.firstArtifactFreeLocked(controller, source, *a, gate)
	}
	if !f.live || !source.IsArtifact() {
		return false
	}
	if costed {
		if f.holder == uuid.Nil {
			priced, err := g.ManaAbilityManaCostForEffect(controller, source, *a)
			if err != nil || !priced.Empty() {
				return false
			}
			f.holder = source.InstanceID
		}
		return f.holder == source.InstanceID
	}
	if !g.firstArtifactFreeLocked(controller, source, *a, gate) {
		return false
	}
	if f.holder == uuid.Nil {
		f.holder = source.InstanceID
		return false
	}
	return f.holder != source.InstanceID
}

// artifactNoteDeferral is the executor's half (#9681): the plan entry the
// first-activation discount pays for, and the artifact activations made
// before it in the plan's order, which are recorded only once it is.
type artifactNoteDeferral struct {
	// first is the index of the entry, or -1 when no entry needs it.
	first int
	held  int
}

// firstArtifactDeferralLocked finds the entry of `plan` that is free only
// as the payer's first artifact activation this turn: an ordinary entry on
// an artifact whose ability charges mana that the discount takes off. -1
// when there is none, when the payer has already activated an artifact's
// ability this turn, or when a costed entry comes before it (that entry
// pays its own cost when it is made, so it could not be held back).
//
// Caller must hold g.mu.
func (g *Game) firstArtifactDeferralLocked(p *Player, plan tapPlan, spend ManaSpendContext) artifactNoteDeferral {
	none := artifactNoteDeferral{first: -1}
	if len(plan) < 2 || g.ArtifactActivationsThisTurn(p.ID) != 0 || g.artifactActivationsAheadLocked(&spend) > 0 {
		return none
	}
	for i, planned := range plan {
		if planned.Costed {
			return none
		}
		card, ok := g.battlefieldCardLocked(planned.CardID)
		if !ok || card == nil || card.Controller != p.ID || !card.IsArtifact() {
			continue
		}
		sp := spend
		ab := g.plannedAbilityLocked(p.ID, *card, planned, &sp)
		if ab != nil && g.firstArtifactFreeLocked(p.ID, *card, *ab, nil) {
			return artifactNoteDeferral{first: i}
		}
	}
	return none
}

// note records the activation the executor just made of plan entry `idx`,
// when its source was an artifact: at once, unless it comes before the
// entry the discount pays for, which is recorded first.
//
// Caller must hold g.mu.
func (d *artifactNoteDeferral) note(g *Game, player uuid.UUID, idx int, wasArtifact bool) {
	if !wasArtifact {
		return
	}
	if d.first >= 0 && idx < d.first {
		d.held++
		return
	}
	g.noteArtifactActivationLocked(player, true)
	if idx == d.first {
		d.flush(g, player)
	}
}

// flush records the activations still held back: after the entry the
// discount pays for, or when the executor finishes without it (a stale
// plan that dropped it).
//
// Caller must hold g.mu.
func (d *artifactNoteDeferral) flush(g *Game, player uuid.UUID) {
	for ; d.held > 0; d.held-- {
		g.noteArtifactActivationLocked(player, true)
	}
	d.first = -1
}
