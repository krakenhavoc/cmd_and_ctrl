package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Discord, Lord of Disharmony — Legendary Creature — Chimera 3/5 {2}{B}{R}
// (Secret Lair Drop, #5462):
//
//	"Flying
//	 At the beginning of your end step, choose a random nonland Magic card
//	 name. Until your next end step, you may cast a copy of a spell with that
//	 name, and mana of any type can be spent to cast it. If you cast a spell
//	 this way, copy this ability if Discord is on the battlefield."
//
// The owner's decision (ADR 0099's 2026-11-30 amendment): the random name is
// chosen from every nonland card the C2 catalog implements, so the copy can
// always be cast (game.ChooseRandomCatalogNonlandNameForEffect, from the game's
// seeded pick stream). The copy is built from the card database's record of
// that card, outside the game (CR 707.13, Garth One-Eye's shape), and may be
// cast at its own timing for its own costs until your next end step, paying
// with mana of any type (CastPermission.AnyType); one not cast by then ceases
// to exist. Casting it runs the permission's follow-up: while this Discord is
// still on the battlefield (the same object, CR 400.7) a copy of this ability
// goes on the stack under its controller, choosing a new name when it
// resolves.
//
// No simplification.
const discordName = "Discord, Lord of Disharmony"

const discordAbilityLabel = "Discord, Lord of Disharmony — choose a random nonland card name; until your next end step you may cast a copy of a spell with that name, spending mana of any type"

// discordCopyCast is "If you cast a spell this way, copy this ability if
// Discord is on the battlefield." An on-disk key.
var discordCopyCast game.CastFollowUpKey

func discordCopied(g *game.Game, f game.CastFollowUp) error {
	if f.Object.ID != f.Source {
		return nil
	}
	if info, ok := g.PermanentForEffect(f.Object); !ok || info.Left {
		return nil
	}
	g.QueueTriggerForPermissionPlayForEffect(f, game.ReflexiveTrigger{
		Label: discordAbilityLabel,
		Body:  discordAbilityCopyBody,
	})
	return nil
}

// discordAbilityCopyBody is the copied ability resolving: the same ability.
// An on-disk key.
var discordAbilityCopyBody = game.ReflexiveBody("discord-lord-of-disharmony/ability-copy",
	func(g *game.Game, item *game.StackItem, _ game.EffectParams) error {
		return discordChooseAndOffer(g, item)
	}, nil)

// discordChooseAndOffer chooses the random name and offers its copy to the
// ability's controller. An empty pool chooses nothing.
func discordChooseAndOffer(g *game.Game, item *game.StackItem) error {
	name := g.ChooseRandomCatalogNonlandNameForEffect()
	if name == "" {
		return nil
	}
	g.EmitEvent(game.Event{Kind: game.EventCardNameChosen, Actor: item.Controller, CardID: item.SourceCardID, Label: name})
	src, _ := g.SourceObjectForEffect(item)
	_, err := g.CopyNamedFromCollectionUntilYourNextEndStepForEffect(game.RandomNameCopyOffer{
		Player:         item.Controller,
		Source:         item.SourceCardID,
		SourceName:     discordName,
		FollowUp:       discordCopyCast,
		FollowUpObject: src,
	}, name)
	return err
}

func init() {
	discordCopyCast = game.RegisterCastFollowUp("discord-lord-of-disharmony/copy-ability", discordCopied)
	effects.Register(effects.Spec{
		OracleID:     "b57d28e8-09dc-441e-837d-cffd81ad78c9",
		Name:         discordName,
		Completeness: effects.CompletenessFull,
		// Flying rides PrintedKeywords.
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBeginEndStep, effects.ByYou, discordAbilityLabel, discordChooseAndOffer),
		},
	})
}
