package cardssh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Shen, Wish Granter — Legendary Creature — Dragon {1}{G}{U}{R}, 6/6
// (Unknown Event, S82 gap7 f171, #6479):
//
//	"Defender, flying
//	 When Shen enters, if you haven't scattered the Dragonstorm Globes
//	 this game, scatter them. (Create seven Dragonstorm Globe token cards
//	 and shuffle them into your library.)
//	 Whenever a permanent named Dragonstorm Globe you control enters, draw
//	 a card. Then if you control seven permanents named Dragonstorm Globe,
//	 you win the game."
//
// The Globes are token cards (S7-11, game/token_card.go). Whether you have
// scattered them this game is read off the game's event log: a Dragonstorm
// Globe token card you created is a scatter, since nothing else makes one.
// The "if" is an intervening one (CR 603.4), checked as Shen enters and
// again as the trigger resolves. The win needs seven Globes under your
// control when the draw is done; a Globe from your deck counts like a
// scattered one.
func init() {
	const globe = "Dragonstorm Globe"
	effects.Register(effects.Spec{
		OracleID:        "15feddee-9e2a-48a9-842b-3e9e9b5664c2",
		Name:            "Shen, Wish Granter",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"defender", "flying"},
		Triggered: []game.TriggeredAbility{
			effects.InterveningIfYou("you haven't scattered the Dragonstorm Globes this game", func(g *game.Game, you uuid.UUID) bool {
				return !ShenScatteredTheGlobes(g, you)
			}, effects.WhenThisEnters("Shen, Wish Granter — scatter the Dragonstorm Globes",
				effects.Do(effects.CheckTokenCards("Shen, Wish Granter", effects.CreateTokenCards{Name: globe, N: 7, Zone: game.ZoneLibrary, Shuffle: true})))),
			effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := effects.EnteredUnderYourControl(ev, source, g, true)
				return ok && game.PermanentHasName(c, globe)
			}, "Shen, Wish Granter — draw a card; then you win the game if you control seven Dragonstorm Globes",
				effects.Do(effects.DrawCards{N: 1}, effects.If{Cond: effects.CondBoard{Name: "you control seven permanents named Dragonstorm Globe", Test: func(ctx *effects.Context) bool {
					return len(effects.PermanentsYouControlNamed(ctx.Game, ctx.Controller(), globe)) >= 7
				}}, Then: []effects.Applier{effects.WinTheGame{}}})),
		},
	})
}

// ShenScatteredTheGlobes reports whether `you` have scattered the
// Dragonstorm Globes this game: created Dragonstorm Globe token cards.
func ShenScatteredTheGlobes(g *game.Game, you uuid.UUID) bool {
	for _, ev := range g.Events {
		if ev.Kind == game.EventTokenCardCreated && ev.Actor == you && ev.Label == "Dragonstorm Globe" {
			return true
		}
	}
	return false
}
