package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Captain (Rank) — Rank (Black Lotus Unknown Planechase, GAP7 batch f236,
// seam S7-21, #6479):
//
//	"The Big Chair — You choose the starting player. You start the game
//	 with a Treasure token.
//	 Command Codes — {4}: Gain control of target creature until end of
//	 turn. Untap that creature. Until end of turn, it gains haste and can't
//	 attack its owner. Activate only once."
//
// A Rank card in its owner's command zone (game/rank.go). The Big Chair is
// start-of-game data: its owner is the chooser of the opening-roll window
// with no roll (on an Archenemy table the archenemy goes first, CR 103.1b),
// and a Treasure is created under its owner's control as the hands are
// dealt. Command Codes is Threaten activated from the command zone, once
// per game; "can't attack its owner" is the effect's, not an ability the
// creature gains, so a later "loses all abilities" leaves it.
//
// No simplification.
func init() {
	const name = "Captain (Rank)"
	effects.Register(effects.Spec{
		OracleID:     "e51f49d9-eb81-41dc-bef0-40a733e4061d",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Rank: &game.RankPregame{
			ChoosesStartingPlayer: true,
			StartingTokens:        []game.Card{effects.RuleDefinedToken(effects.TreasureToken())},
		},
		Activated: []effects.ActivatedAbility{{
			Label:    "Command Codes — {4}: Gain control of target creature until end of turn. Untap that creature. Until end of turn, it gains haste and can't attack its owner. Activate only once.",
			Zones:    effects.RankZone,
			Cost:     effects.ManaCost("{4}"),
			Purpose:  effects.ForTargets(effects.ThreatensTarget(0)),
			Targets:  effects.TargetCreature("target creature"),
			OnlyOnce: true,
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok {
					return nil
				}
				if err := effects.ThreatenAndGrant(ctx, id, name+" — Command Codes", "haste"); err != nil {
					return err
				}
				return effects.ScopedEffectFor{
					Target:   id,
					Mods:     []game.Mod{game.CantAttackOwnerByEffectMod()},
					Duration: effects.DurationUntilEndOfTurn(ctx),
					Label:    name + " — Command Codes: it can't attack its owner until end of turn",
				}.Apply(ctx)
			},
		}},
	})
}
