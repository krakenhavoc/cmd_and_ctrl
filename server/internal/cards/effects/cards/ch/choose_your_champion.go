package cardsch

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Choose Your Champion — Scheme (Duskmourn Commander, GAP7 batch f214,
// seam S7-19, ADR 0231):
//
//	"When you set this scheme in motion, target opponent chooses a player.
//	 Until your next turn, only you and the chosen player can cast spells
//	 and attack with creatures."
//
// The targeted opponent picks any player (themselves, the archenemy or
// another). Every other player still in the game then gets, until the
// archenemy's next turn begins: an outright cast ban (Mandate of Peace's
// PlayerStatic) and a can't-attack grant against each other player and
// the permanents they control, both read by the engine's own gates. The
// players are fixed as the ability resolves (CR 611.2c); "your next turn"
// is the scheme controller's. With the target gone the ability does
// nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f860665e-9410-4d68-ad41-c064cf209ad3",
		Name:         "Choose Your Champion",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenYouSetThisSchemeInMotion("Choose Your Champion — target opponent chooses a player; until your next turn only you and that player can cast spells and attack",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					opp := effects.OpponentTarget(ctx)
					if opp == uuid.Nil {
						return nil
					}
					return effects.ChoosePlayer{
						Chooser:  opp,
						Among:    effects.Players,
						Question: "Choose Your Champion — choose a player; until the archenemy's next turn only they and that player can cast spells and attack",
						ThenKey:  chooseYourChampionChosen,
					}.Apply(ctx)
				}),
				effects.TargetPlayer("target opponent", effects.Opponent())),
		},
	})
}

const chooseYourChampionLabel = "Choose Your Champion"

// chooseYourChampionChosen restricts everyone but the archenemy and the
// chosen player. An on-disk key: never renamed, never reused.
var chooseYourChampionChosen = effects.ChoosePlayerThen("option-pick/choose-your-champion-chosen",
	func(ctx *effects.Context, chosen uuid.UUID, _ []uuid.UUID) error {
		g := ctx.Game
		you := ctx.Controller()
		var all []uuid.UUID
		for _, p := range g.Seats {
			if p != nil && !p.Eliminated {
				all = append(all, p.ID)
			}
		}
		for _, x := range all {
			if !g.IsOpponent(you, x) || x == chosen {
				continue
			}
			g.GrantCastBanForEffect(x, game.CastBanRule{Kind: game.CastBanOutright}, chooseYourChampionLabel, ctx.Source(), g.UntilYourNextTurnDuration(you))
			for _, y := range all {
				if y != x {
					g.GrantCantAttackPlayerUntilTurnOfForEffect(x, y, you, chooseYourChampionLabel, ctx.Source())
				}
			}
		}
		return nil
	})
