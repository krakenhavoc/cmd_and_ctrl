package cardsap

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Assemble from Parts — Instant {B} (Alchemy: Innistrad, S82 gap8 g004, #6479):
//
//	"Target creature card in your graveyard perpetually gains "{1}{B}{B}, Exile
//	 this card from your graveyard: Shuffle it into its owner's library. Create
//	 a token that's a copy of it, except it's a 4/4 black Zombie in addition to
//	 its other types. Activate only as a sorcery.""
//
// Effluence Devourer's shape: the quoted ability is a bundle this card registers
// (ADR 0093), granted perpetually (S7-04) to the card, and it functions from the
// graveyard. The exile is the cost, so "it" is the card in exile: the token copy
// reads its copiable values there (CR 707.2; a perpetual change is not a copiable
// value), the exceptions are Anikthea's (black, a Zombie in addition to its other
// types, 4/4), and the card is then shuffled into its owner's library. The copy is
// read before the shuffle only because the card's values are the same either
// way; no ability of either object can tell the order.
//
// No simplification.
func init() {
	const key = "assemble-from-parts/zombie-copy-from-graveyard"
	const text = "{1}{B}{B}, Exile this card from your graveyard: Shuffle it into its owner's library. Create a token that's a copy of it, except it's a 4/4 black Zombie in addition to its other types. Activate only as a sorcery."
	effects.Register(effects.Spec{
		OracleID:     "13c97cb2-fc77-4d4b-8cfb-747f4d448151",
		Name:         "Assemble from Parts",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		Targets:      effects.TargetCardInGraveyard("target creature card in your graveyard", effects.YouOwn(), effects.Creature()),
		Grants: []effects.AbilityGrant{{
			Key:  key,
			Zone: game.ZoneGraveyard,
			Activated: []effects.ActivatedAbility{{
				Label:        text,
				Cost:         effects.Plus(effects.ManaCost("{1}{B}{B}"), effects.ExileThis()),
				Zones:        []game.ZoneKind{game.ZoneGraveyard},
				SorcerySpeed: true,
				Effect:       assembleFromPartsCopyAndShuffle,
			}},
			Text: text,
		}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			ids := effects.LegalTargetCardIDs(ctx)
			if len(ids) == 0 {
				return nil
			}
			return effects.PerpetuallyModifyCard(ctx, ids[0], game.GrantAbilitiesMod(key))
		},
	})
}

// assembleFromPartsCopyAndShuffle is the granted ability's body: the exiled
// card is shuffled into its owner's library and its controller's token copy of
// it is a 4/4 black Zombie in addition to its other types.
func assembleFromPartsCopyAndShuffle(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	id := item.SourceCardID
	owner := uuid.Nil
	if c, ok := g.LookupCardForEffect(id); ok {
		owner = c.Owner
	}
	reader := g.TextReaderForEffect(item)
	if err := (effects.CreateTokenCopy{Controller: item.Controller, Copy: id, N: 1, Except: func(t *game.Card) {
		v := game.PrintedValues{TypeLine: t.TypeLine}
		for _, sub := range reader.TextSubtypes("Zombie") {
			v.AddSubtype(sub)
		}
		t.TypeLine = v.TypeLine
		t.Power, t.Toughness = 4, 4
		t.VariableToughness = false
		t.PrintedPTKnown = true
		t.SetCopyExceptionColors(reader.TextColors("B")...)
	}}).Apply(ctx); err != nil {
		return err
	}
	if owner == uuid.Nil {
		return nil
	}
	return g.TuckCardsToLibraryKeyedForEffect([]uuid.UUID{id}, game.TuckOptions{}, game.KeyedTail{Ref: effects.ThenShuffle, Player: owner})
}
