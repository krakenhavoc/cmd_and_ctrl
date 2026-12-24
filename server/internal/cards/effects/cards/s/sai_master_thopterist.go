package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sai, Master Thopterist — Legendary Creature — Human Artificer
// {2}{U}, 1/4 (EDHREC rank 820):
//
//	"Whenever you cast an artifact spell, create a 1/1 colorless
//	 Thopter artifact creature token with flying.
//	 {1}{U}, Sacrifice two artifacts: Draw a card."
//
// The artifact deck's token engine: every rock, every Treasure spell,
// every equipment is a flier. The cast trigger is Beast Whisperer's
// shape; the Thopter is itself an artifact, so it feeds the
// artifact-ETB payoffs (Reckless Fireweaver) as printed.
//
// "{1}{U}, Sacrifice two artifacts: Draw a card." is a mana component
// plus a sacrifice cost with a count of two (#747, SacrificeN). Sai is
// not an artifact, so she is never one of the two. Its purpose declares
// the card it draws (ADR 0126 §6), so the bot prices the row by the card
// against the two artifacts (#4991).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "52241b9c-7a69-4176-9234-8bdab09d8e64",
		Name:         "Sai, Master Thopterist",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.On(game.EventCast, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Actor != source.Controller {
					return false
				}
				spell, ok := g.LookupCardForEffect(ev.CardID)
				return ok && spell.IsArtifact()
			}, "Sai, Master Thopterist — create a Thopter", effects.Do(effects.CreateToken{
				Template: effects.TokenCard("1/1 colorless Thopter artifact with flying"),
				N:        1,
			})),
				// #6696: what each such cast gives.
				game.Purpose{Fires: game.FiresYouCast, CastSpells: game.CastSpellsArtifact, Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 1, CreatureTokenToughness: 1, CreatureTokenKeywords: "flying"}),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{U}, Sacrifice two artifacts: Draw a card.",
			Purpose: game.Purpose{Answers: game.AnswerValue, Draws: 1},
			Cost:    effects.Plus(effects.ManaCost("{1}{U}"), effects.SacrificeN(2, "two artifacts", effects.Artifact())),
			Effect:  effects.Do(effects.DrawCards{N: 1}),
		}},
	})
}
