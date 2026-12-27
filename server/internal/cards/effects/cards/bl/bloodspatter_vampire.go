package cardsbl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Bloodspatter Vampire — Creature — Vampire {1}{B}, 2/1 (Unknown Event, S82 gap
// batch f052, #6479):
//
//	"Flying
//	 If an opponent would create a Clue, they create a Blood instead. (It's an
//	 artifact with '{1}, {T}, Discard a card, Sacrifice this artifact: Draw a
//	 card.')"
//
// A token-creation replacement (CR 701.7b, 614.1a), Bilbo's and Flitwing's
// shape watching the other players: every Clue in a creation by a player who is
// not this permanent's controller becomes a Blood, the counts kept, and the
// groups of other kinds in the same instruction left alone. Investigating makes
// its Clue through that same creation, so it is the Blood that arrives, and the
// investigate event still happens.
//
// No simplification.
func init() {
	isClue := func(t game.Card) bool { return t.HasSubtype("Clue") }
	effects.Register(effects.Spec{
		OracleID:        "734b7c3d-3736-4288-b49c-a72a96e256e8",
		Name:            "Bloodspatter Vampire",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Replacements: []game.ReplacementEffect{{
			Watches: []game.EventKind{game.EventTokenCreated},
			AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
				return ev.Kind == game.RepEventCreateTokens && ev.TokenController != uuid.Nil &&
					g.IsOpponent(src.Controller, ev.TokenController) && ev.TokenTemplatesMatch(isClue)
			},
			Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
				ev.ReplaceTokenKindsWhere(isClue, effects.BloodToken())
				return nil
			},
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID { return src.Controller },
			Label:      "Bloodspatter Vampire: an opponent creates a Blood instead of a Clue",
		}},
	})
}
