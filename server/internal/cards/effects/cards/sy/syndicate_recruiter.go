package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Syndicate Recruiter — Creature — Vampire Rogue {2}{U}{B}, 4/5 (Alchemy):
//
//	"Flying, ward {1}
//	 When Syndicate Recruiter enters, mill four cards. Then if there are five
//	 or more mana values among cards in your graveyard, conjure a card named
//	 Dig Up the Body into your hand."
//
// The count is read after the mill, over the whole graveyard, as the
// different mana values among its cards (a land counts as 0, CR 202.3).
// Dig Up the Body is a real conjured card (ADR 0099 amendment 2026-11-24).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "d746290f-f7e7-4f73-b0a4-58ecaa56ffe8",
		Name:            "Syndicate Recruiter",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.Ward(effects.WardMana("{1}"), "Syndicate Recruiter — ward {1}"),
			effects.WhenThisEnters("Syndicate Recruiter — mill four cards; then if there are five or more mana values among cards in your graveyard, conjure a card named Dig Up the Body into your hand",
				effects.Do(
					effects.MillCards{N: 4},
					effects.If{
						Cond: effects.CondBoard{
							Name: "there are five or more mana values among cards in your graveyard",
							Test: func(ctx *effects.Context) bool { return effects.SncFiveMVs(ctx.Game, ctx.Controller()) },
						},
						Then: []effects.Applier{effects.CheckConjure("Syndicate Recruiter",
							effects.Conjure{Names: []string{"Dig Up the Body"}, Zone: game.ZoneHand})},
					})),
		},
	})
}
