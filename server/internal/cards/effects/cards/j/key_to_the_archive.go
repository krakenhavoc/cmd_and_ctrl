package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Key to the Archive — Artifact {4} (Alchemy: Innistrad, Arena; S82 gap7
// batch f210, #6479):
//
//	"This artifact enters tapped.
//	 When this artifact enters, draft a card from this artifact's
//	 spellbook, then discard a card.
//	 {T}: Add two mana in any combination of colors."
//
// The draft is the S7-18 seam (spellbooks.go); its keyed tail asks for the
// discard once the drafted card is in hand, so the drafted card may be the
// one discarded (CR 701.9a: the player chooses).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "16cdfb7f-43af-4561-bfff-1c8477c73990",
		Name:         "Key to the Archive",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.SelfEntersTapped()},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Key to the Archive — draft a card from Key to the Archive's spellbook, then discard a card",
				effects.Do(effects.DraftFromSpellbook{Book: effects.CheckSpellbook("Key to the Archive"), ThenTail: keyToTheArchiveDiscard})),
		},
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: effects.AnyCombinationOfColors(2),
			Label:    "Add two mana in any combination of colors",
		}},
	})
}

// keyToTheArchiveDiscard is "then discard a card", after the draft. An
// on-disk key: never renamed, never reused.
var keyToTheArchiveDiscard = effects.CardTail("spellbook/key-to-the-archive-discard", func(ctx *effects.Context, _ game.TailOutcome) error {
	ctx.Game.QueueDiscardChoiceForEffect(game.DiscardPrompt{Player: ctx.Controller(), Source: ctx.Source(), N: 1})
	return nil
})
