package cardso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ominous Traveler — {2} Creature — Human 1/1 (Alchemy: Innistrad, GAP9
// batch h004, #6479):
//
//	"When this creature enters, draft a card from Ominous Traveler's
//	 spellbook. That card perpetually gains prismatic and 'When you cast
//	 this spell, return a creature named Ominous Traveler you control to its
//	 owner's hand.'"
//
// The draft is S7-18's (three different cards of the spellbook S8-34 checked
// in, one picked, conjured into the hand). The card that lands perpetually
// gains prismatic (S8-34, the owner's Q16 a) and the cast trigger, a bundle
// this card registers and grants perpetually (S7-04; Racketeer Boss's
// shape): a spell on the stack has no layer pass, so the trigger comes from
// the card's perpetual grants and resolves above the spell. As it resolves,
// its controller returns one creature they control named Ominous Traveler
// (their choice when there are several; nothing when there is none) to its
// owner's hand. The name is the literal one, not a self-reference.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "52c768a0-0ac6-48df-95f5-1b6e5308caa4",
		Name:         "Ominous Traveler",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: ominousTravelerReturnGrant,
			Triggered: []game.TriggeredAbility{
				effects.WhenYouCastThisSpell("This spell — return a creature named Ominous Traveler you control to its owner's hand",
					ominousTravelerReturn),
			},
			Text: "When you cast this spell, return a creature named Ominous Traveler you control to its owner's hand.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Ominous Traveler — draft a card from Ominous Traveler's spellbook; it perpetually gains prismatic and a cast trigger",
				effects.Do(effects.DraftFromSpellbook{
					Book:     effects.CheckSpellbook("Ominous Traveler"),
					Zone:     game.ZoneHand,
					ThenTail: ominousTravelerDrafted,
				})),
		},
	})
}

// ominousTravelerReturnGrant is the bundle's key. An on-disk identity.
const ominousTravelerReturnGrant = "ominous-traveler/cast-return"

// ominousTravelerDrafted gives the drafted card prismatic and the cast
// trigger, both perpetually. An on-disk key: never renamed, never reused.
var ominousTravelerDrafted = effects.CardTail("then/ominous-traveler-drafted", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		if err := effects.GainPrismatic(ctx, id); err != nil {
			return err
		}
		if err := ctx.Game.PerpetuallyModifyForEffect(id, "Ominous Traveler", game.GrantAbilitiesMod(ominousTravelerReturnGrant)); err != nil {
			return err
		}
	}
	return nil
})

// ominousTravelerNamed is "a creature named Ominous Traveler you control".
func ominousTravelerNamed(g *game.Game, you uuid.UUID) []uuid.UUID {
	return effects.PermanentsControlledByMatching(g, you, func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
		return c.IsCreature() && game.PermanentHasName(c, "Ominous Traveler")
	})
}

func ominousTravelerReturn(g *game.Game, item *game.StackItem) error {
	ids := ominousTravelerNamed(g, item.Controller)
	switch len(ids) {
	case 0:
		return nil
	case 1:
		return effects.BounceToHand{Target: ids[0]}.Apply(effects.NewContext(g, item).AsGroupMember())
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:    item.Controller,
		FromPlayer: item.Controller,
		Source:     item.SourceCardID,
		Question:   "Return a creature named Ominous Traveler you control to its owner's hand",
		Cards:      ids,
		Min:        1,
		Max:        1,
		Zone:       game.ZoneBattlefield,
		LiveZone:   game.ZoneBattlefield,
		ThenKey:    ominousTravelerReturnPicked,
	})
	return nil
}

// ominousTravelerReturnPicked bounces the pick. An on-disk key.
var ominousTravelerReturnPicked = game.RegisterChooseCardsThen("choose-cards/ominous-traveler-return",
	func(g *game.Game, r game.CardsChosen) error {
		for _, id := range r.Picked {
			if err := effects.NothingIfGone(g.BounceToHandForEffect(id)); err != nil {
				return err
			}
		}
		return nil
	})
