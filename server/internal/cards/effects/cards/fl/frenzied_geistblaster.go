package cardsfl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Frenzied Geistblaster — Creature — Human Wizard {1}{R}, 2/2 (Alchemy:
// Innistrad: Midnight Hunt, S82 GAP7 batch f108, #6479):
//
//	"Prowess
//	 When this creature enters, if there are twenty or more instant and/or
//	 sorcery cards among cards in your graveyard, hand, and library, you may
//	 discard a card. If you do, seek an instant or sorcery card."
//
// Prowess is the engine keyword. The enter trigger has an intervening "if"
// (CR 603.4): twenty or more instant and sorcery cards among the controller's
// graveyard, hand and library, counted as it would trigger and again as it
// resolves. The discard is optional; only if a card was discarded does the
// seek (seek.go, seam S7-03) find one instant or sorcery card of the library.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "385d93ac-2bac-46b4-8a5d-84c186de57a6",
		Name:            "Frenzied Geistblaster",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"prowess"},
		Triggered: []game.TriggeredAbility{
			effects.InterveningIf(effects.CondPlayers{
				Name:  "there are twenty or more instant and/or sorcery cards among cards in your graveyard, hand, and library",
				Reads: effects.PlayerReads{effects.HandAny(game.FootprintYou)},
				// The graveyard: any card that changes zones could be one of them.
				Board: true,
				Test:  func(ctx *effects.Context) bool { return frenziedGeistblasterTwentyOrMore(ctx.Game, ctx.Controller()) },
			}, frenziedGeistblasterEnters()),
		},
	})
}

// frenziedGeistblasterEnters is the enters trigger, with its "if" checked as
// it would trigger; the row's CondPlayers checks it again as it resolves.
func frenziedGeistblasterEnters() game.TriggeredAbility {
	t := effects.WhenThisEnters("Frenzied Geistblaster — you may discard a card; if you do, seek an instant or sorcery card",
		func(g *game.Game, item *game.StackItem) error {
			return g.PlayerDiscardsThenKeyedForEffect(game.DiscardPrompt{
				Player:   item.Controller,
				Source:   item.SourceCardID,
				N:        1,
				UpTo:     true,
				Question: "Frenzied Geistblaster — you may discard a card",
			}, frenziedGeistblasterDiscarded, nil)
		})
	t.AppliesTo = effects.AllOf(t.AppliesTo, func(_ game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		return frenziedGeistblasterTwentyOrMore(g, source.Controller)
	})
	return t
}

// frenziedGeistblasterTwentyOrMore counts the instant and sorcery cards of
// the player's graveyard, hand and library.
func frenziedGeistblasterTwentyOrMore(g *game.Game, you uuid.UUID) bool {
	p := g.PlayerByIDForEffect(you)
	if p == nil {
		return false
	}
	n := 0
	for _, z := range []*game.Zone{p.Graveyard, p.Hand, p.Library} {
		if z == nil {
			continue
		}
		for _, c := range z.Cards {
			if c.IsInstant() || c.IsSorcery() {
				n++
			}
		}
	}
	return n >= 20
}

var frenziedGeistblasterDiscarded = game.RegisterDiscardThen("choose-cards/frenzied-geistblaster-seek",
	func(g *game.Game, r game.DiscardsDone) error {
		if len(r.Discarded.Cards()) == 0 {
			return nil
		}
		return effects.Seek{N: 1, Match: func(c game.Card) bool { return c.IsInstant() || c.IsSorcery() }}.Apply(effects.KeyedContext(g, r.Player, r.Source))
	})
