package cardspr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Predict — Instant {1}{U} (Secret Lair Drop):
//
//	"Choose a card name, then target player mills a card. If a card with the chosen
//	 name was milled this way, you draw two cards. Otherwise, you draw a card."
//
// The spell's controller (not the target) is asked for a card name (Petra Sphinx's
// keyed card-name prompt, free text, CR 201.2: a split or double-faced card matches
// under any face), then the target player mills one card as a mill (CR 701.17), and
// the card that reached the graveyard is compared with the name: a match draws two,
// anything else, an empty library included, draws one. The caster draws. A target that
// is illegal as the spell resolves makes the whole spell do nothing (CR 608.2b).
//
// No simplification.
func init() {
	predictNamed = game.RegisterTail("predict/named", predictNamedBody)
	predictMilled = game.RegisterTail("predict/milled", predictMilledBody)
	effects.Register(effects.Spec{
		OracleID:     "72a7faa0-cb0c-4841-84f3-e340b19fe045",
		Name:         "Predict",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 1, Answers: game.AnswerValue},
		Targets:      effects.TargetPlayer("target player"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			player, ok := effects.FirstLegalPlayerTarget(ctx)
			if !ok {
				return nil
			}
			ctx.Game.QueueCardNameChoiceKeyedForEffect(item.Controller, item.SourceCardID, "Predict — choose a card name",
				game.KeyedTail{Ref: predictNamed, Player: item.Controller, Source: item.SourceCardID, Carry: []uuid.UUID{player}})
			return nil
		},
	})
}

var predictNamed, predictMilled game.TailRef

// predictNamedBody mills the target once a name is chosen.
func predictNamedBody(g *game.Game, o game.TailOutcome) error {
	if len(o.Tail.Carry) == 0 || g.PlayerByIDForEffect(o.Tail.Carry[0]) == nil {
		return nil
	}
	return g.MillToZoneKeyedMovedForEffect(o.Tail.Carry[0], 1, game.ZoneGraveyard, game.KeyedTail{
		Ref: predictMilled, Player: o.Tail.Player, Source: o.Tail.Source, Word: o.Tail.Word,
	})
}

// predictMilledBody draws two when the milled card has the chosen name, else one.
func predictMilledBody(g *game.Game, o game.TailOutcome) error {
	n := 1
	for _, id := range o.IDs {
		if c, ok := g.LookupCardForEffect(id); ok && game.CardNameMatches(c, o.Tail.Word) {
			n = 2
			break
		}
	}
	return effects.DrawCards{Player: o.Tail.Player, N: n}.Apply(effects.KeyedContext(g, o.Tail.Player, o.Tail.Source))
}
