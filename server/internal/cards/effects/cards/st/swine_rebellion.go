package cardsst

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Swine Rebellion — Sorcery {2}{G} (Alchemy: Wilds of Eldraine, Arena; S82
// GAP8 g042, S8-26, #6479):
//
//	"If you control three or more Boars with different names, conjure each
//	 card from the Three Pigs spellbook onto the battlefield. If you control
//	 two or fewer Boars with different names, conjure two cards of your
//	 choice from the Three Pigs spellbook into your hand, then put one of
//	 them onto the battlefield."
//
// The count is taken as the spell resolves (CR 608.2h): the number of
// different names among the Boars you control. Three or more conjures all
// three Pigs onto the battlefield at once. Otherwise the whole spellbook is
// offered twice (spellbooks.go, ConjureFromSpellbookOfYourChoice; "two cards
// of your choice" does not say different, so the second pick may repeat the
// first), each into the hand; the second carries the first on its keyed
// tail, and once both have landed the caster picks one of the two still in
// their hand to put onto the battlefield (Relics of the Rubblebelt's shape).
// A card no longer in the hand is not offered; with one left it is put
// without a question.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "39e84302-785f-40d4-8ac7-8bb0ee6857cb",
		Name:         "Swine Rebellion",
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			book := effects.CheckSpellbook("Three Pigs")
			if swineRebellionBoarNames(ctx) >= 3 {
				_, err := ctx.Game.ConjureForEffect(game.ConjureSpec{
					Player: ctx.Controller(),
					Source: ctx.Source(),
					Names:  effects.Spellbook(book),
					Zone:   game.ZoneBattlefield,
				})
				return err
			}
			return effects.ConjureFromSpellbookOfYourChoice{Book: book, ThenTail: swineRebellionSecond}.Apply(ctx)
		},
	})
}

// swineRebellionBoarNames counts the different names among the Boars the
// caster controls.
func swineRebellionBoarNames(ctx *effects.Context) int {
	var boars []game.Card
	you := ctx.Controller()
	for _, c := range ctx.Game.BattlefieldCardsForEffect() {
		if c.Controller == you && c.HasSubtypeWord("Boar") {
			boars = append(boars, c)
		}
	}
	return game.DifferentNameCount(boars)
}

// swineRebellionSecond is the second conjure, carrying the first card. An
// on-disk key: never renamed, never reused.
var swineRebellionSecond = effects.CardTail("spellbook/swine-rebellion-second", func(ctx *effects.Context, o game.TailOutcome) error {
	return effects.ConjureFromSpellbookOfYourChoice{Book: "Three Pigs", ThenTail: swineRebellionPut, Carry: o.IDs}.Apply(ctx)
})

// swineRebellionPut asks which of the two conjured cards goes onto the
// battlefield. An on-disk key: never renamed, never reused.
var swineRebellionPut = effects.CardTail("spellbook/swine-rebellion-put", func(ctx *effects.Context, o game.TailOutcome) error {
	var opts []game.ChoiceOption
	for _, id := range append(slices.Clone(o.Tail.Carry), o.IDs...) {
		z := ctx.Game.FindCardZoneForEffect(id)
		if z == nil || z.Kind != game.ZoneHand || z.Owner != ctx.Controller() {
			continue
		}
		c, ok := ctx.Game.LookupCardForEffect(id)
		if !ok {
			continue
		}
		opts = append(opts, game.ChoiceOption{Label: c.PublicName(), Cards: []uuid.UUID{id}})
	}
	switch len(opts) {
	case 0:
		return nil
	case 1:
		return ctx.Game.PutFromHandOntoBattlefieldKeyedForEffect(opts[0].Cards[0], game.HandEntryOptions{}, game.KeyedTail{})
	}
	return effects.PickOption{
		Question: "Swine Rebellion — put one of those cards onto the battlefield",
		Options:  opts,
		ThenKey:  swineRebellionPicked,
	}.Apply(ctx)
})

// swineRebellionPicked puts the chosen card onto the battlefield, if it is
// still in its owner's hand. An on-disk key: never renamed, never reused.
var swineRebellionPicked = effects.OptionPickThen("option-pick/swine-rebellion-put", func(ctx *effects.Context, r game.OptionPicked) error {
	if r.Option == nil || len(r.Option.Cards) == 0 {
		return nil
	}
	id := r.Option.Cards[0]
	if z := ctx.Game.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneHand {
		return nil
	}
	return ctx.Game.PutFromHandOntoBattlefieldKeyedForEffect(id, game.HandEntryOptions{}, game.KeyedTail{})
})
