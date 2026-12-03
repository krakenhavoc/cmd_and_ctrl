package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Great Juggernaut — Legendary Artifact Creature — Juggernaut {3}{R},
// 5/3 (Unknown Event, S82 gap7 batch f074, #6479):
//
//	"At the beginning of your upkeep, sacrifice The Great Juggernaut unless
//	 you discard a card.
//	 Whenever The Great Juggernaut attacks, shuffle your library then exile
//	 the top card of your library. You may play that card without paying
//	 its mana cost this turn."
//
// "Unless you discard a card" is "you may discard a card; if you don't,
// sacrifice it" (CR 118.12a): a player with an empty hand cannot pay, so
// sacrifices it. The attack trigger shuffles, then exiles the top card with
// a this-turn permission to play it for {0} (a land is played as a land, and
// a spell is cast free; CR 118.9, 305.1).
//
// No simplification.
func init() {
	const upkeep = "The Great Juggernaut — sacrifice it unless you discard a card"
	effects.Register(effects.Spec{
		OracleID:     "539c5bb8-d5d0-4901-a45b-594514948be6",
		Name:         "The Great Juggernaut",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep(upkeep, func(g *game.Game, item *game.StackItem) error {
				if !effects.SourceIsStillThisPermanent(g, item) {
					return nil
				}
				cost, action := effects.DiscardPayment(1).Prompt()
				return effects.UpkeepPayUnless{
					Chooser:  item.Controller,
					Cost:     cost,
					Action:   action,
					Question: upkeep,
					Else:     greatJuggernautSacrifice,
				}.Apply(effects.NewContext(g, item))
			}),
			effects.WheneverThisAttacks("The Great Juggernaut — shuffle, then exile the top card; you may play it without paying its mana cost this turn",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					you := ctx.Controller()
					if err := (effects.ShuffleLibrary{Player: you}).Apply(ctx); err != nil {
						return err
					}
					p := g.PlayerByIDForEffect(you)
					if p == nil || p.Library == nil {
						return nil
					}
					top, err := p.Library.Top()
					if err != nil {
						return nil
					}
					return effects.ExileWithPermission{Target: top.InstanceID, GrantTo: you, CostOverride: "{0}"}.Apply(ctx)
				}),
		},
	})
}

// greatJuggernautSacrifice is the "or else": The Great Juggernaut is
// sacrificed. An on-disk key: never renamed, never reused.
var greatJuggernautSacrifice = effects.PayUnlessBranches("pay-unless/the-great-juggernaut-sacrifice", nil,
	func(ctx *effects.Context, r game.PayUnlessAnswer) error {
		return effects.SacrificePermanent{Target: r.Source}.Apply(ctx)
	})
