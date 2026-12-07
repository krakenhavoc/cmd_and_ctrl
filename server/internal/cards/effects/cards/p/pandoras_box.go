package cardsp

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pandora's Box — {5} Artifact (Astral, GAP8 batch g009, #6479):
//
//	"{3}, {T}: Choose a random summon card from all players' decks. For each
//	 player, flip a coin. If the flip ends up heads, put a token creature
//	 into play and treat it as though an exact copy of the chosen summon card
//	 were just played."
//
// In Oracle terms: a "summon card" is a creature card (CR Glossary, "Summon
// (Obsolete)"), a player's deck in a game is their library (CR 401.1), and
// "put a token creature into play" is creating a token, which enters under
// its creator's control (CR 111.2), here the ability's controller. One
// creature card is drawn at random, on the keyed pick stream, from every
// library of a player still in the game; then the controller flips one coin
// for each such player (CR 705.1) and creates one token copy of the card for
// each heads (CR 707.2: the card's copiable values, "an exact copy … just
// played", so its enters abilities trigger). No creature card in any library
// makes nothing (CR 608.2b). No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "943b0fee-21af-4ef3-9cb5-c061a45e0256",
		Name:         "Pandora's Box",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label: "{3}, {T}: Choose a random summon card from all players' decks. For each player, flip a coin. If the flip ends up heads, put a token creature into play and treat it as though an exact copy of the chosen summon card were just played.",
			// Creature tokens at instant speed: blockers (ADR 0142).
			Purpose: game.Purpose{Tokens: 1, CreatureTokens: 1, Answers: game.AnswerMakesBlocker},
			Cost:    effects.Plus(effects.ManaCost("{3}"), effects.TapCost()),
			Effect:  pandorasBoxResolve,
		}},
	})
}

func pandorasBoxResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	var pool []uuid.UUID
	players := 0
	for _, p := range g.Seats {
		if p == nil || p.Eliminated {
			continue
		}
		players++
		if p.Library == nil {
			continue
		}
		for _, c := range p.Library.Cards {
			if c.IsCreature() {
				pool = append(pool, c.InstanceID)
			}
		}
	}
	if len(pool) == 0 || players == 0 {
		return nil
	}
	chosen := g.ChooseAtRandomForEffect(effects.RandomDraw(ctx), pool, 1)[0]
	tmpl, ok := effects.TokenCopyTemplate(g, chosen)
	if !ok {
		return nil
	}
	faces, err := g.FlipCoinsForEffect(effects.RandomDraw(ctx), players)
	if err != nil {
		return err
	}
	heads := 0
	for _, h := range faces {
		if h {
			heads++
		}
	}
	if heads == 0 {
		return nil
	}
	return effects.CreateTokenCopies(ctx, item.Controller, tmpl, heads)
}
