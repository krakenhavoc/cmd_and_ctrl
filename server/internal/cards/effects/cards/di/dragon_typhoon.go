package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dragon Typhoon — Kindred Enchantment — Dragon {4}{R}{R} (Alchemy: Tarkir:
// Dragonstorm, Arena; S82 gap7 batch f212, #6479):
//
//	"Whenever you cast a Dragon or noncreature spell, draft a card from Dragon
//	 Typhoon's spellbook and put it onto the battlefield.
//	 Channel — {2}{R}{R}, Discard this card: Create a 4/4 red Dragon creature
//	 token with flying."
//
// Firespitter Whelp's disjunctive cast trigger (one ability, however many halves
// the spell meets); the draft is the S7-18 seam (spellbooks.go), into the
// battlefield. The channel ability works from the hand (CR 702.34a-style: a
// discard cost paid from the hand) and makes the printed Dragon token.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "db79b170-743d-4c86-87bb-e1e7e90b63fa",
		Name:         "Dragon Typhoon",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCast(effects.Or(effects.Noncreature(), effects.HasSubtype("Dragon")),
				"Dragon Typhoon — draft a card from Dragon Typhoon's spellbook and put it onto the battlefield",
				effects.Do(effects.DraftFromSpellbook{Book: effects.CheckSpellbook("Dragon Typhoon"), Zone: game.ZoneBattlefield})),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "Channel — {2}{R}{R}, Discard this card: Create a 4/4 red Dragon creature token with flying.",
			Purpose: game.Purpose{Answers: game.AnswerMakesBlocker, Tokens: 1},
			Cost:    effects.Plus(effects.ManaCost("{2}{R}{R}"), effects.DiscardThis()),
			Zones:   []game.ZoneKind{game.ZoneHand},
			Effect:  effects.Do(effects.CreateToken{Template: effects.TokenCard("4/4 red Dragon with flying"), N: 1}),
		}},
	})
}
