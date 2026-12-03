package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Jund 'Em Out — Sorcery {B}{R}{G} (Mystery Booster 2 playtest card, S82
// #5465):
//
//	Retrace
//	Choose one at random. Create a copy of the chosen card. You may cast
//	the copy without paying its mana cost.
//	• Abrupt Decay • Blightning • Bloodbraid Elf • Lightning Bolt
//	• Liliana of the Veil • Tarmogoyf
//
// The bullets are modes (CR 700.2) chosen at random as the spell is cast
// (CR 700.2a). Nothing is left for the caster to pick, so the draw is a
// cast-time value (game.ChooseModeAtRandomForEffect, which also announces
// EventModesChosenAtRandom) rather than a mode prompt, and a copy of the
// spell keeps the chosen card (CR 700.2g). As it resolves, the copy of the
// chosen card is made outside the game from its Oracle record (CR 707.13,
// Garth One-Eye's seam) and offered for a free cast during the resolution
// (CR 707.12, 608.2g); a copy nobody casts ceases to exist (CR 707.10a).
func init() {
	effects.Register(effects.Spec{
		OracleID:         "e3051f3c-65c1-46cd-b02c-ed89b84d2768",
		Name:             "Jund 'Em Out",
		Completeness:     effects.CompletenessFull,
		Purpose:          game.Purpose{Answers: game.AnswerValue},
		CastableZones:    []game.ZoneKind{game.ZoneGraveyard},
		AlternativeCosts: []game.AlternativeCost{effects.Retrace("{B}{R}{G}")},
		CastTimeValues: []game.CastTimeValue{{
			Key: jundEmOutChosen,
			Value: func(g *game.Game, item *game.StackItem) int {
				return g.ChooseModeAtRandomForEffect(game.RandomDraw{Player: item.Controller, Source: item.SourceCardID}, len(jundEmOutNames))
			},
		}},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			i, ok := ctx.CastValue(jundEmOutChosen)
			if !ok {
				i = ctx.Game.ChooseModeAtRandomForEffect(effects.RandomDraw(ctx), len(jundEmOutNames))
			}
			if i < 0 || i >= len(jundEmOutNames) {
				return nil
			}
			// A caster who has left the game makes no copy (ErrPlayerNotFound).
			_, _ = ctx.Game.CopyNamedCardAndOfferCastForEffect(game.CardCopyOffer{
				Player:           ctx.Controller(),
				Source:           ctx.Source(),
				SourceName:       "Jund 'Em Out",
				Cost:             "{0}",
				Timing:           game.TimingFlash,
				DuringResolution: true,
			}, jundEmOutNames[i])
			return nil
		},
	})
}

const jundEmOutChosen = "chosen_card"

var jundEmOutNames = effects.CheckNamedCardCopies("Jund 'Em Out",
	[]string{"Abrupt Decay", "Blightning", "Bloodbraid Elf", "Lightning Bolt", "Liliana of the Veil", "Tarmogoyf"})
