package cardsw

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// World-Bottling Kit — Artifact {5} (Unhinged, #6479 f163):
//
//	"{5}, Sacrifice this artifact: Choose a Magic set. Exile all permanents
//	 with that set's expansion symbol except for basic lands."
//
// A permanent's expansion symbol is the set of the printing its card shows
// (game.PrintedFacts, S7-10). The set is a keyed option pick over the sets
// whose symbol some permanent on the battlefield shows: naming any other set
// exiles nothing, so the choice that matters is whole, and a table waiting on
// it is a restore point. The exile is one simultaneous event and skips basic
// lands; a permanent with no printing has no symbol and stays.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "73b60b8c-3110-4e44-a972-f4f6776b095e",
		Name:         "World-Bottling Kit",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepAllPermanents, How: game.SweepExile, Partial: true}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{5}, Sacrifice this artifact: Choose a Magic set. Exile all permanents with that set's expansion symbol except for basic lands.",
			Cost:    effects.Plus(effects.ManaCost("{5}"), effects.SacrificeThis()),
			Purpose: game.Purpose{Answers: game.AnswerRemove},
			Effect: func(g *game.Game, item *game.StackItem) error {
				var options []game.ChoiceOption
				seen := map[string]bool{}
				for _, c := range g.BattlefieldCardsForEffect() {
					p := c.Facts()
					if p == nil || p.SetCode == "" || seen[p.SetCode] {
						continue
					}
					seen[p.SetCode] = true
					options = append(options, game.ChoiceOption{Label: effects.ExpansionSymbolOption(p)})
				}
				if len(options) == 0 {
					return nil
				}
				return effects.PickOption{
					Question: "World-Bottling Kit — choose a Magic set",
					Options:  options,
					ThenKey:  worldBottlingKitSetThen,
				}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}

var worldBottlingKitSetThen = effects.OptionPickThen("option-pick/world-bottling-kit-set", func(ctx *effects.Context, r game.OptionPicked) error {
	if r.Option == nil {
		return nil
	}
	return effects.ExileAllMatching{Match: func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
		p := c.Facts()
		return p != nil && p.SetCode != "" && effects.ExpansionSymbolOption(p) == r.Option.Label && !(c.IsLand() && c.HasSupertype("basic"))
	}}.Apply(ctx)
})
