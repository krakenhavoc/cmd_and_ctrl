package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// First Officer (Rank) — Rank (Black Lotus Unknown Planechase, S82 seam S10-04, #6479):
//
//	"Executive Authority — Your starting and maximum hand size is eight.
//	 Second in Command — {2}: You may activate another player's rank ability this turn (even if they already have).
//	 Activate only once."
//
// A Rank card in its owner's command zone (game/rank.go). Executive Authority
// is a start-of-game rule (game.RankPregame.StartingHandSize: the opening hand
// and every mulligan's hand are eight) and a maximum-hand-size static that
// works from the command zone (CR 402.2).
//
// Second in Command is built on owner answer Q23's reading
// (docs/rulings/un-readings.md): once this turn, its activator may activate
// another player's rank ability as though they controlled it, paying its cost
// (game/other_rank_activation.go). The other rank's "Activate only once" does
// not stop it ("even if they already have"), and the activator is the "you" of
// that ability. The permission ends with the turn.
func init() {
	const name = "First Officer (Rank)"
	effects.Register(effects.Spec{
		OracleID:        "6291b9e4-333a-42f5-8d0f-af77f67b8a42",
		Name:            name,
		Completeness:    effects.CompletenessFull,
		CaveatIsReading: true,
		Caveats:         []string{"Second in Command lets you activate one other player's rank ability once this turn, as though you controlled it and paying its cost."},
		Rank:            &game.RankPregame{StartingHandSize: 8},
		HandSize:        []game.HandSizeStatic{{Kind: game.HandSizeSet, N: 8}},
		Activated: []effects.ActivatedAbility{{
			Label:    "Second in Command — {2}: You may activate another player's rank ability this turn (even if they already have). Activate only once.",
			Purpose:  game.Purpose{Answers: game.AnswerValue},
			Zones:    effects.RankZone,
			Cost:     effects.ManaCost("{2}"),
			OnlyOnce: true,
			Effect: func(g *game.Game, item *game.StackItem) error {
				g.GrantOtherRankActivationForEffect(item.Controller)
				return nil
			},
		}},
	})
}
