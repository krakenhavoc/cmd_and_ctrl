package cardsr

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Relics of the Rubblebelt — Sorcery {2}{G} (Alchemy: Murders at Karlov
// Manor, Arena; S82 gap7 batch f211, #6479):
//
//	"Draft a card from Relics of the Rubblebelt's spellbook twice, then put
//	 one of those cards onto the battlefield tapped."
//
// Two drafts in turn (the S7-18 seam, spellbooks.go), each into the hand;
// the second carries the first card on its keyed tail, and once both have
// landed the caster picks one of the two still in their hand to put onto
// the battlefield tapped. A card no longer in the hand (or a draft its
// caster could not answer) is not offered; with one left it is put without
// a question.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "015dd954-f82f-40e9-9dcc-f9efa8c6ec9a",
		Name:         "Relics of the Rubblebelt",
		Completeness: effects.CompletenessFull,
		OnResolve: effects.ResolveSteps(effects.DraftFromSpellbook{
			Book: effects.CheckSpellbook("Relics of the Rubblebelt"), ThenTail: relicsOfTheRubblebeltSecond,
		}),
	})
}

// relicsOfTheRubblebeltSecond is the second draft, carrying the first card.
// An on-disk key: never renamed, never reused.
var relicsOfTheRubblebeltSecond = effects.CardTail("spellbook/relics-of-the-rubblebelt-second", func(ctx *effects.Context, o game.TailOutcome) error {
	return effects.DraftFromSpellbook{
		Book: "Relics of the Rubblebelt", ThenTail: relicsOfTheRubblebeltPut, Carry: o.IDs,
	}.Apply(ctx)
})

// relicsOfTheRubblebeltPut asks which of the drafted cards goes onto the
// battlefield. An on-disk key: never renamed, never reused.
var relicsOfTheRubblebeltPut = effects.CardTail("spellbook/relics-of-the-rubblebelt-put", func(ctx *effects.Context, o game.TailOutcome) error {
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
		return ctx.Game.PutFromHandOntoBattlefieldKeyedForEffect(opts[0].Cards[0], game.HandEntryOptions{Tapped: true}, game.KeyedTail{})
	}
	return effects.PickOption{
		Question: "Relics of the Rubblebelt — put one of those cards onto the battlefield tapped",
		Options:  opts,
		ThenKey:  relicsOfTheRubblebeltPicked,
	}.Apply(ctx)
})

// relicsOfTheRubblebeltPicked puts the chosen card onto the battlefield
// tapped, if it is still in its owner's hand. An on-disk key: never
// renamed, never reused.
var relicsOfTheRubblebeltPicked = effects.OptionPickThen("option-pick/relics-of-the-rubblebelt-put", func(ctx *effects.Context, r game.OptionPicked) error {
	if r.Option == nil || len(r.Option.Cards) == 0 {
		return nil
	}
	id := r.Option.Cards[0]
	if z := ctx.Game.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneHand {
		return nil
	}
	return ctx.Game.PutFromHandOntoBattlefieldKeyedForEffect(id, game.HandEntryOptions{Tapped: true}, game.KeyedTail{})
})
