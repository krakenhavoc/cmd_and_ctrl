package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Mystical Archive — Land (Alchemy: Strixhaven, Arena; S82 gap7 batch f212,
// #6479):
//
//	"As this land enters, draft a card from The Mystical Archive's spellbook and
//	 exile it face down.
//	 {T}: Add {C}.
//	 {1}, {T}: Add two mana in any combination of colors. Spend this mana only to
//	 cast spells that aren't from your starting deck.
//	 {2}, {T}: Put a card exiled with this land into its owner's hand."
//
// The draft is the S7-18 seam (spellbooks.go), asked as the land enters and off
// the stack (CR 614.12); its keyed tail exiles the drafted card face down (CR
// 406.3a) and linked to this land as the object it is (CR 607.2a). The second
// mana ability's spend restriction is S7-06's "not from your starting deck"
// (game.ManaRestrictSpellNotFromStartingDeck): a conjured card, a sideboard or
// companion card, a token, a copy and a spell its caster does not own all pay for
// it; an activation never does. The last ability puts the card exiled with this
// land into its owner's hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "195f0d16-691c-4a0c-979b-7c23add615cc",
		Name:         "The Mystical Archive",
		Completeness: effects.CompletenessFull,
		AsEnters: func(card *game.Card, ctx *effects.Context) error {
			kctx := effects.KeyedContext(ctx.Game, card.Controller, card.InstanceID)
			return effects.DraftFromSpellbook{Book: effects.CheckSpellbook("The Mystical Archive"), ThenTail: mysticalArchiveExile}.Apply(kctx)
		},
		ManaAbilities: []effects.ManaAbility{
			{
				Cost:     effects.ManaAbilityCost{Tap: true},
				Produced: "{C}",
				Label:    "{T}: Add {C}",
			},
			{
				Cost:         effects.ManaAbilityCost{Mana: "{1}", Tap: true},
				Produced:     effects.AnyCombinationOfColors(2),
				Label:        "{1}, {T}: Add two mana in any combination of colors. Spend this mana only to cast spells that aren't from your starting deck",
				Restrictions: []string{game.ManaRestrictSpellNotFromStartingDeck},
			},
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, {T}: Put a card exiled with this land into its owner's hand.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{2}"), effects.TapCost()),
			Effect: effects.Do(effects.Instruction(func(ctx *effects.Context) error {
				ref, ok := ctx.SourceRef()
				if !ok {
					return nil
				}
				linked := ctx.Game.ExiledWithForEffect(game.PermissionCardRef(ref))
				if len(linked) == 0 {
					return nil
				}
				return ctx.Game.BounceToHandForEffect(linked[0].InstanceID)
			})),
		}},
	})
}

// mysticalArchiveExile exiles the drafted card face down, linked to the land.
// An on-disk key: never renamed, never reused.
var mysticalArchiveExile = effects.CardTail("spellbook/the-mystical-archive-exile", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		if _, err := ctx.Game.ExileFaceDownLinkedForEffect(ctx.Source(), ctx.Controller(), id); err != nil {
			return err
		}
	}
	return nil
})
