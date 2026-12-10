package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Support Skyforge — Artifact — Vehicle {3}{W}{U}, 4/4 (Alchemy: Aetherdrift,
// Arena; S82 gap7 batch f208, #6479):
//
//	"Flying, Vigilance
//	 When this Vehicle enters, create four 1/1 colorless Servo artifact
//	 creature tokens.
//	 Whenever this Vehicle attacks, draft a card from Support Skyforge's
//	 spellbook. That card perpetually becomes an artifact creature.
//	 Crew 4"
//
// The enter trigger makes the catalog's Servo tokens; crew is CR 702.122. The
// attack trigger drafts through the S7-18 seam (spellbooks.go) and then gives
// the drafted card the S7-04 perpetual type change: every card of the
// spellbook is an artifact Vehicle, so becoming "an artifact creature" is the
// creature type added to the types it has (game.AddTypesMod), wherever the
// card is.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "8f2edf05-2783-450b-9a64-1f012de200b1",
		Name:            "Support Skyforge",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "vigilance"},
		Purpose:         game.Purpose{Tokens: 4},
		Activated: []effects.ActivatedAbility{{
			Label:   "Crew 4",
			Cost:    effects.CrewCost(4),
			Purpose: game.Purpose{Answers: game.AnswerAnimate},
			Effect:  effects.CrewEffect("Support Skyforge"),
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Support Skyforge — create four 1/1 colorless Servo artifact creature tokens",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 colorless Servo artifact"), N: 4})),
			effects.WheneverThisAttacks("Support Skyforge — draft a card from Support Skyforge's spellbook; that card perpetually becomes an artifact creature",
				effects.Do(effects.DraftFromSpellbook{Book: effects.CheckSpellbook("Support Skyforge"), ThenTail: supportSkyforgeCreature})),
		},
	})
}

// supportSkyforgeCreature is "That card perpetually becomes an artifact
// creature". An on-disk key: never renamed, never reused.
var supportSkyforgeCreature = effects.CardTail("spellbook/support-skyforge-creature", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		if err := effects.PerpetuallyModifyCard(ctx, id, game.AddTypesMod("Artifact", "Creature")); err != nil {
			return err
		}
	}
	return nil
})
