package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Kami of Bamboo Groves — Enchantment Creature — Spirit {G}, 1/1 (Alchemy):
//
//	"When Kami of Bamboo Groves enters the battlefield, you may put a land
//	 card from your hand onto the battlefield tapped.
//	 Channel — {2}{G}, Discard Kami of Bamboo Groves: Conjure two cards
//	 named Forest into your hand."
//
// The land drop is Loam Dweller's (not a land play, CR 305.2a). Channel is an
// activated ability from the hand with the discard as part of its cost. The
// conjured Forests are real basic lands (ADR 0099 amendment 2026-11-24): their
// mana comes from the basic land type, as any Forest's does.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ce2e564d-8b5f-48a0-ae71-777c066de244",
		Name:         "Kami of Bamboo Groves",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Kami of Bamboo Groves — you may put a land card from your hand onto the battlefield tapped",
				effects.Do(effects.MayPutALandFromHandTapped("Kami of Bamboo Groves"))),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "Channel — {2}{G}, Discard Kami of Bamboo Groves: Conjure two cards named Forest into your hand.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{2}{G}"), effects.DiscardThis()),
			Zones:   []game.ZoneKind{game.ZoneHand},
			Effect: effects.Do(effects.CheckConjure("Kami of Bamboo Groves",
				effects.Conjure{Names: []string{"Forest", "Forest"}, Zone: game.ZoneHand})),
		}},
	})
}
