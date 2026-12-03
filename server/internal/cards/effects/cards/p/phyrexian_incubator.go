package cardsp

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Phyrexian Incubator — Artifact {5} (Unknown Event, S82 gap7 f066, #6479):
//
//	"{3}, {T}, Sacrifice Phyrexian Incubator: Search your library for any
//	 number of Phyrexian cards or cards with phyrexian back faces, exile them,
//	 then incubate 2 that many times. Then shuffle."
//
// SearchLibrary's unbounded pick into exile, whose tail reads how many cards
// were exiled and makes that many Incubators with two +1/+1 counters each
// (Incubate{N: 2, Times: n}); the library is shuffled once the search is done.
// A Phyrexian card is one with the Phyrexian subtype on any face; a card with a
// Phyrexian back face is a card whose second or later face is one.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "17f40bb7-e5f3-4fe2-a3a5-485b9938e65f",
		Name:         "Phyrexian Incubator",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label: "{3}, {T}, Sacrifice Phyrexian Incubator: Search your library for any number of Phyrexian cards or cards with phyrexian back faces, " +
				"exile them, then incubate 2 that many times. Then shuffle.",
			Purpose: game.Purpose{Answers: game.AnswerValue, Tokens: 1},
			Cost:    effects.Plus(effects.ManaCost("{3}"), effects.TapCost(), effects.SacrificeThis()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				return effects.SearchLibrary{
					Player:    item.Controller,
					Predicate: phyrexianIncubatorFinds,
					Dest:      game.ZoneExile,
					Unbounded: true,
					Shuffle:   true,
					ThenTail:  ctx.ItemTail(phyrexianIncubatorTail),
					Reason:    "Phyrexian Incubator — search for any number of Phyrexian cards or cards with phyrexian back faces",
				}.Apply(ctx)
			},
		}},
	})
}

// phyrexianIncubatorTail makes the Incubators: two counters each, once for every
// card the search exiled.
var phyrexianIncubatorTail = effects.CardTail("tail/phyrexian-incubator-incubate", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	return effects.Incubate{N: 2, Times: len(o.IDs)}.Apply(ctx)
})

// phyrexianIncubatorFinds is "a Phyrexian card or a card with a phyrexian back
// face".
func phyrexianIncubatorFinds(c game.Card) bool {
	if c.HasSubtypeWord("Phyrexian") {
		return true
	}
	for i, f := range c.Faces {
		if i == 0 {
			continue
		}
		if _, sub, ok := strings.Cut(f.TypeLine, "—"); ok {
			for _, w := range strings.Fields(sub) {
				if strings.EqualFold(w, "Phyrexian") {
					return true
				}
			}
		}
	}
	return false
}
