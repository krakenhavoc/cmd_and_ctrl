package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Psychic Paper — Artifact — Equipment {2} (Doctor Who, #6097, GAP2 b10):
//
//	"As this Equipment becomes attached to a creature, choose a creature
//	 card name and a creature type.
//	 Equipped creature has ward {1}, it can't be blocked, and its name and
//	 creature type are the last chosen name and creature type.
//	 Equip {2}"
//
// The choice is an AsAttached clause (Dinosaur Headdress's seam): the
// engine's one attach verb runs it every time the Paper becomes attached
// to a creature it was not already on. It asks the Paper's controller for
// a creature card name and a creature type, and both answers are stored on
// the Paper itself (its chosen name and named tribe), so "the last chosen"
// is what the Paper holds. A new attachment forgets the old answers before
// it asks, so the creature it now equips never wears the last one's name.
//
// The name prompt is a CREATURE card name prompt (game.CardNamePrompt
// CreatureCardName): the answer is checked against the card database and
// stored in its spelling, and anything else is refused (CR 201.4b-d). The
// type prompt is the ordinary CR 205.3m vocabulary (the ruling: an existing
// creature type, never a card type or supertype).
//
// The equipped creature's name is SET (CR 612.8, layer 3: it loses any
// names it had and has only that one) and its creature type replaces its
// creature types (CR 205.1a, layer 4: its card types and other subtypes
// stay). Ward is a triggered ability granted the way Brotherhood Regalia
// grants it (WardAttached), and "can't be blocked" is the CR 509.1b
// restriction RestrictAttached carries. The name and type parts are one
// continuous effect with the rest, so they keep applying once started
// (CR 613.6, ContinuesAfterRemoval).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "110b601c-bf38-4985-8de6-fcb477f543a8",
		Name:         "Psychic Paper",
		Completeness: effects.CompletenessFull,
		AsAttached:   psychicPaperChoose,
		Static: []game.StaticAbility{
			effects.RestrictAttached(game.CantBeBlocked),
			{
				Label:                 "Equipped creature's name is the last chosen name.",
				Layer:                 game.Layer3Text,
				ContinuesAfterRemoval: true,
				AppliesTo:             effects.AttachedToSource,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
					if source == nil || source.ChosenName == "" {
						return
					}
					// CR 612.8: only the specified name, so no other name
					// it was given in an earlier timestamp either.
					c.Name = source.ChosenName
					c.AllNonlegendaryCreatureNames = false
				},
			},
			{
				Label:                 "Equipped creature's creature type is the last chosen creature type.",
				Layer:                 game.Layer4Type,
				ContinuesAfterRemoval: true,
				AppliesTo:             effects.AttachedToSource,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
					if source == nil || source.NamedTribe == "" {
						return
					}
					c.SetCreatureTypes([]string{source.NamedTribe})
				},
			},
		},
		Triggered: []game.TriggeredAbility{
			effects.WardAttached(effects.WardMana("{1}"), "Psychic Paper — ward {1}"),
		},
		Activated: []effects.ActivatedAbility{effects.EquipAbility("{2}")},
	})
}

// psychicPaperChoose is the "as this Equipment becomes attached to a
// creature" choice: forget the last answers, then ask for a creature card
// name and a creature type, each stored on the Paper as it is answered.
func psychicPaperChoose(card *game.Card, ctx *effects.Context) error {
	if card.AttachedTo.Kind != game.TargetCard {
		return nil
	}
	g := ctx.Game
	g.ForgetChosenNameAndTribeForEffect(card.InstanceID)
	g.QueueCardNamePromptForEffect(game.CardNamePrompt{
		Chooser:          card.Controller,
		Source:           card.InstanceID,
		Reason:           "Psychic Paper — choose a creature card name for the equipped creature",
		CreatureCardName: true,
	})
	g.QueueCreatureTypeChoiceForEffect(card.Controller, card.InstanceID,
		"Psychic Paper — choose a creature type for the equipped creature")
	return nil
}
