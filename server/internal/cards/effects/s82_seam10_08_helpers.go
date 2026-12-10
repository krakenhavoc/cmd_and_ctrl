package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam10_08_helpers.go — S10-08 (#6479): putting a card from the hand
// onto the battlefield in combat. Super haste (game/super_haste.go) and
// Reverse Ninja's Ustujnin, the blocking mirror of ninjutsu (ninjutsu.go).

// SuperHaste is the printed keyword "Super haste" (Rocket-Powered Turbo
// Slug): the special action game.SuperHasteOffer. Give it to the card as
//
//	SpecialActions: []game.SpecialAction{SuperHaste()},
func SuperHaste() game.SpecialAction {
	return game.SuperHasteOffer()
}

// SuperHasteToCreaturesInHandAtSpeed is Need for Speed's "speed 4 and
// higher and super haste": while its controller's speed is at least
// minSpeed, each creature card in their hand has super haste.
func SuperHasteToCreaturesInHandAtSpeed(minSpeed int) game.SpecialActionGrant {
	return game.SpecialActionGrant{Kind: game.SpecialActionSuperHaste, Zone: game.ZoneHand, MinSpeed: minSpeed}
}

// ReturnedBlocking is the attacking creature the permanent the
// announcement's return-to-hand cost returned was blocking as it was
// returned (game.PaidCost.ReturnedBlocking), uuid.Nil when it was
// blocking nothing. Ustujnin's "blocking the same creature".
func (c *Context) ReturnedBlocking() uuid.UUID {
	return c.Paid().ReturnedBlocking
}

// ReturnABlockingCreature is Ustujnin's cost component: "Return a blocking
// creature you control to hand". A cost, not a target (CR 601.2h).
func ReturnABlockingCreature() game.AbilityCost {
	return ReturnAPermanentToHand("a blocking creature you control", Creature(), BlockingCreature())
}

// ustujninLabelPrefix starts an Ustujnin row's label.
const ustujninLabelPrefix = "Ustujnin "

// Ustujnin is "Ustujnin <cost>" (Reverse Ninja), whose reminder text is
// the whole of it: "(<cost>, Return a blocking creature you control to
// hand: Put this card onto the battlefield from your hand blocking the
// same creature.)" Ninjutsu read backwards, and built the way Ninjutsu
// is: an activated ability that functions only while the card is in its
// owner's hand, whose cost (a blocking creature to return) is its whole
// timing restriction, so it can be activated from the declare blockers
// step until combat ends (CR 506.4). It uses the stack, as ninjutsu does.
//
// The creature the returned one was blocking is read by the cost's payer
// before the bounce (PaidCost.ReturnedBlocking). The card enters blocking
// that creature without being declared a blocker (CR 509.4), through
// stampEntryBlockerLocked; an attacker that has left combat leaves it on
// the battlefield blocking nothing. Not a ninjutsu ability, so nothing
// that reads "ninjutsu abilities" sees it.
func Ustujnin(cost string) ActivatedAbility {
	return ActivatedAbility{
		Label: ustujninLabelPrefix + cost + " (" + cost + ", Return a blocking creature you control to hand: " +
			"Put this card onto the battlefield from your hand blocking the same creature.)",
		Cost:  Plus(ManaCost(cost), ReturnABlockingCreature()),
		Zones: []game.ZoneKind{game.ZoneHand},
		// ADR 0142: as ninjutsu's, the cost pulls a blocker out of reach.
		Purpose: game.Purpose{Answers: game.AnswerSurvive},
		Effect:  ustujninEnter,
	}
}

// ustujninEnter is the ability body: put the source card from its owner's
// hand onto the battlefield blocking the creature the returned one was
// blocking. Package-level, nothing captured (undo resolves it against a
// cloned game). The card must still be the object whose ability this is
// (CR 400.7), in its owner's hand (CR 608.2a), as ninjutsuEnter checks.
func ustujninEnter(g *game.Game, item *game.StackItem) error {
	id := item.SourceCardID
	z := g.FindCardZoneForEffect(id)
	if z == nil || z.Owner != item.Controller || z.Kind != game.ZoneHand {
		return nil
	}
	if c, ok := g.LookupCardForEffect(id); !ok || c.ObjectEpoch != item.SourceEpoch {
		return nil
	}
	_, err := g.PutFromHandOntoBattlefieldForEffect(id, game.ZoneEntryOptions{
		Controller: item.Controller,
		Blocking:   NewContext(g, item).ReturnedBlocking(),
	})
	return err
}
