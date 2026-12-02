package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

const wrennAndOneMana = "wrenn-and-one/tap-for-g"

// Wrenn and One — Land Planeswalker — Wrenn, loyalty 1 (Mystery Booster 2
// playtest):
//
//	"+1: Wrenn and One gains "{T}: Add {G}" until your next turn.
//	 −1: Create a 1/1 green Squirrel creature token.
//	 −4: You get an emblem with "At the beginning of your precombat main
//	 phase, add {G} for each creature you control.""
//
// A land and a planeswalker at once. As a land it is played, not cast (CR
// 305.1, 305.9): the land drop puts it onto the battlefield, and its
// starting loyalty is stamped as it enters, as for any planeswalker
// (CR 306.5b). Its loyalty abilities are a planeswalker's (CR 606.3).
// The +1 grants Hydro-Man's mana bundle shape to itself with an "until
// your next turn" duration; the −4 emblem's trigger adds the mana as it
// resolves, counting the creatures you control then.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "7b587921-00d3-42c0-b295-b62310173390",
		Name:            "Wrenn and One",
		Completeness:    effects.CompletenessFull,
		StartingLoyalty: 1,
		Grants: []effects.AbilityGrant{{
			Key: wrennAndOneMana,
			Mana: []effects.ManaAbility{{
				Cost:     effects.ManaAbilityCost{Tap: true},
				Produced: "{G}",
				Label:    "{T}: Add {G}",
			}},
			Text: "{T}: Add {G}.",
		}},
		Emblem: &effects.EmblemSpec{
			Label: "Wrenn and One emblem",
			Text:  "At the beginning of your precombat main phase, add {G} for each creature you control.",
			Triggered: []game.TriggeredAbility{
				effects.AtYourPrecombatMain("Wrenn and One emblem — add {G} for each creature you control", func(g *game.Game, item *game.StackItem) error {
					n := effects.CountControlled(g, item.Controller, func(c game.Card) bool { return c.IsCreature() })
					if n <= 0 {
						return nil
					}
					return g.AddManaWithOptionsForEffect(item.Controller, item.SourceCardID, "", game.AddManaOptions{Amount: effects.ManaN(n, "G")})
				}),
			},
		},
		Activated: []effects.ActivatedAbility{
			{
				Label: "+1: Wrenn and One gains \"{T}: Add {G}\" until your next turn.",
				Cost:  effects.LoyaltyCost(1),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					src := ctx.Source()
					if !effects.OnBattlefield(g, src) || effects.SourceIsNewObject(g, item) {
						return nil
					}
					return effects.ScopedEffectFor{
						Target:   src,
						Mods:     []game.Mod{game.GrantAbilitiesMod(wrennAndOneMana)},
						Duration: effects.DurationUntilYourNextTurn(ctx, item.Controller),
						Label:    "Wrenn and One — {T}: Add {G} until your next turn",
					}.Apply(ctx)
				},
			},
			{
				Label:   "−1: Create a 1/1 green Squirrel creature token.",
				Cost:    effects.LoyaltyCost(-1),
				Purpose: game.Purpose{Tokens: 1, CreatureTokens: 1},
				Effect:  effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 green Squirrel"), N: 1}),
			},
			{
				Label:  "−4: You get an emblem with \"At the beginning of your precombat main phase, add {G} for each creature you control.\"",
				Cost:   effects.LoyaltyCost(-4),
				Effect: effects.Do(effects.CreateEmblem{}),
			},
		},
	})
}
