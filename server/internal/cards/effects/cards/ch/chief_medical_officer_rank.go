package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Chief Medical Officer (Rank) — Rank (Black Lotus Unknown Planechase,
// GAP7 batch f236, seam S7-21, #6479):
//
//	"Bio-Filtration System — You start at 50 life.
//	 Resuscitation Pack — {5}: Return target creature card from your
//	 graveyard to the battlefield. Activate only as a sorcery and only
//	 once."
//
// A Rank card in its owner's command zone (game/rank.go). Its owner's
// starting life is 50 in place of the table's (a vanguard's life modifier
// still applies on top). Resuscitation Pack is activated from the command
// zone at sorcery speed, once per game.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "53310037-4e69-46eb-8025-1126a668700f",
		Name:         "Chief Medical Officer (Rank)",
		Completeness: effects.CompletenessFull,
		Rank:         &game.RankPregame{StartingLife: 50},
		Activated: []effects.ActivatedAbility{{
			Label:        "Resuscitation Pack — {5}: Return target creature card from your graveyard to the battlefield. Activate only as a sorcery and only once.",
			Purpose:      effects.ForTargets(effects.Reanimates(0)), // #7625
			Zones:        effects.RankZone,
			Cost:         effects.ManaCost("{5}"),
			Targets:      effects.TargetCreatureInYourGraveyard(),
			SorcerySpeed: true,
			OnlyOnce:     true,
			Effect: func(g *game.Game, item *game.StackItem) error {
				_, _ = effects.ReanimateSingleTarget(effects.NewContext(g, item), item.Controller)
				return nil
			},
		}},
	})
}
