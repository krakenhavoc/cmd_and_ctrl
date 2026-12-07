package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Roalesk, Prime Specimen — Legendary Creature — Human Mutant {2}{G}{U}, 4/5
// (Alchemy: Murders at Karlov Manor, S9-21 #6479):
//
//	"Flying
//	 Whenever Roalesk, Prime Specimen or another permanent you control is
//	 turned face up, you may pay {X}. If you do, if X is 1 or more, conjure a
//	 duplicate of a random creature card with mana value X into your hand.
//	 Cloak it. It gains "{G/U}: Turn this creature face up" for as long as it
//	 remains face down.
//	 Disguise {G}{U}"
//
// X is chosen and paid as the trigger resolves (MayPayX, CR 608.2d); paying
// 0 conjures nothing. The duplicate comes from the C2 catalog (S7-17's random
// card, a creature card with exactly that mana value), goes to its owner's
// hand, and is then cloaked from there: it enters face down as a 2/2 with
// ward {2} (CR 701.58a). The granted row is an ADR 0093 bundle in a scoped
// record lasting "for as long as it remains face down"
// (game.WhilePinnedRemainsFaceDown): once the permanent is turned face up,
// by the row or any other way, the grant is over for good (CR 611.2b), and a
// cloaked permanent that leaves is a new object (CR 400.7). Turning it face
// up is game.TurnFaceUpForEffect, the same tail as the special action, so a
// cloaked creature card turned up by the row triggers Roalesk again.
//
// No simplifications.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "e7627740-ec16-4863-b004-3d3db1cd8720",
		Name:             "Roalesk, Prime Specimen",
		Completeness:     effects.CompletenessFull,
		PrintedKeywords:  []string{"flying"},
		AlternativeCosts: []game.AlternativeCost{effects.Disguise("{G}{U}")},
		Grants: []effects.AbilityGrant{{
			Key: roaleskTurnUpGrant,
			Activated: []effects.ActivatedAbility{{
				Label:   "{G/U}: Turn this creature face up.",
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Cost:    effects.ManaCost("{G/U}"),
				Effect:  roaleskTurnThisFaceUp,
			}},
			Text: "{G/U}: Turn this creature face up.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventTurnedFaceUp, roaleskYourPermanentTurnedFaceUp, roaleskLabel, roaleskResolve),
		},
	})
}

const (
	roaleskLabel       = "Roalesk, Prime Specimen — you may pay {X} to conjure and cloak a creature card with mana value X"
	roaleskTurnUpGrant = "roalesk-prime-specimen/turn-face-up"
)

// roaleskYourPermanentTurnedFaceUp is "Roalesk or another permanent you
// control is turned face up", read after it turned up (CR 708.8).
func roaleskYourPermanentTurnedFaceUp(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventTurnedFaceUp {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.Controller == source.Controller
}

func roaleskResolve(g *game.Game, item *game.StackItem) error {
	return effects.MayPayX{
		Cost:  "{X}",
		Label: "Roalesk, Prime Specimen",
		Buys:  "conjure a random creature card with mana value X and cloak it",
		Goal:  effects.XAsHighAsYouCan,
		Unit:  game.PayAmountCards,
		Then:  roaleskPaid,
	}.Apply(effects.NewContext(g, item))
}

// roaleskPaid is the paid half: X is r.Number. "If X is 1 or more" is
// checked here, so paying 0 does nothing.
var roaleskPaid = effects.PayUnlessBranches("pay-unless/roalesk-prime-specimen-conjure-cloak",
	func(ctx *effects.Context, r game.PayUnlessAnswer) error {
		if r.Number < 1 {
			return nil
		}
		ids, err := effects.ConjureRandomCardFor(ctx, ctx.Controller(), game.ZoneHand, false, effects.RandomCreatureWithManaValue(r.Number))
		if err != nil || len(ids) == 0 {
			return err
		}
		entries := make([]game.BatchEntry, 0, len(ids))
		for _, id := range ids {
			entries = append(entries, game.BatchEntry{CardID: id, From: game.ZoneHand})
		}
		return ctx.Game.CloakCardsKeyedForEffect(entries, ctx.Controller(),
			game.KeyedTail{Ref: roaleskCloaked, Player: ctx.Controller(), Source: ctx.Source()})
	}, nil)

// roaleskCloaked gives each cloaked permanent the row for as long as it
// remains face down.
var roaleskCloaked = game.RegisterTail("roalesk-prime-specimen/cloaked-gains-turn-face-up", func(g *game.Game, o game.TailOutcome) error {
	for _, id := range o.IDs {
		d, ok := g.ForAsLongAsPinnedFaceDownDuration(id)
		if !ok {
			continue
		}
		g.RegisterScopedEffectForEffect(o.Tail.Source, g.PinnedObjectsLocked(id),
			[]game.Mod{game.GrantAbilitiesMod(roaleskTurnUpGrant)}, d,
			`Roalesk, Prime Specimen — it gains "{G/U}: Turn this creature face up"`)
	}
	return nil
})

// roaleskTurnThisFaceUp is the granted row: "Turn this creature face up",
// on the permanent the ability came from if it is still that object.
func roaleskTurnThisFaceUp(g *game.Game, item *game.StackItem) error {
	if !effects.SourceIsStillThisPermanent(g, item) {
		return nil
	}
	g.TurnFaceUpForEffect(item.SourceCardID, item.Controller, item.SourceCardID)
	return nil
}
