package cardsr

import (
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Reflective Gate — Artifact Land — Gate Food (Unknown Event, S82 gap7 f068,
// #6479):
//
//	"{T}: Add {C}.
//	 {T}: Add one mana of any color that shares a color with a permanent a player
//	 controls.
//	 {2}, {T}, Sacrifice this land: You gain 3 life."
//
// The second mana ability computes its colours as it is activated, from the
// layered colours of every permanent on the battlefield (any player's, itself
// colourless): Mox Amber's ProducedFunc shape. With no coloured permanent it
// produces nothing, and still taps.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dc9192c2-cc45-42ae-a340-68a9e088f459",
		Name:         "Reflective Gate",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{
			{
				Cost:     effects.ManaAbilityCost{Tap: true},
				Produced: "{C}",
				Label:    "{T}: Add {C}",
			},
			{
				Cost:         effects.ManaAbilityCost{Tap: true},
				ProducedFunc: reflectiveGateColors,
				Label:        "{T}: Add one mana of any color that shares a color with a permanent a player controls",
			},
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, {T}, Sacrifice this land: You gain 3 life.",
			Purpose: game.Purpose{Answers: game.AnswerValue, LifeGain: 3},
			Cost:    effects.Plus(effects.ManaCost("{2}"), effects.TapCost(), effects.SacrificeThis()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.GainLife{Player: item.Controller, Amount: 3}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}

// reflectiveGateColors is the pipe string of the colours some permanent has.
func reflectiveGateColors(g *game.Game, _, _ uuid.UUID) string {
	var out []string
	for _, c := range g.BattlefieldCardsForEffect() {
		for _, col := range c.Effective().Colors {
			col = strings.ToUpper(col)
			if strings.Contains("WUBRG", col) && len(col) == 1 && !containsFold(out, col) {
				out = append(out, col)
			}
		}
	}
	if len(out) == 0 {
		return ""
	}
	return "{" + strings.Join(out, "|") + "}"
}

func containsFold(list []string, s string) bool {
	for _, x := range list {
		if strings.EqualFold(x, s) {
			return true
		}
	}
	return false
}
