package cardsb

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Barbed Wire — Artifact {3} (Mercadian Masques, S82 #5619):
//
//	"At the beginning of each player's upkeep, this artifact deals 1 damage
//	 to that player.
//	 {2}: Prevent the next 1 damage that would be dealt by this artifact
//	 this turn."
//
// The upkeep trigger is Sulfuric Vortex's shape. The ability is a CR 615.7
// charged shield (game.ModPreventFromSource with an Amount of 1) against
// this artifact as the source, to any recipient: each 1 damage it would
// deal is prevented until the charge is spent, and the rest is dealt.
// Each activation is its own 1-point shield. The artifact is pinned as the
// object it is now (CR 400.7), so a shield does not follow it through a
// flicker.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cdc6e187-73d2-4f79-a0ff-daa6d2de5bdb",
		Name:         "Barbed Wire",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBeginUpkeep, func(ev game.Event, _ *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return ev.Actor != uuid.Nil
			}, "Barbed Wire — 1 damage to that player", func(g *game.Game, item *game.StackItem) error {
				p := effects.TriggeringActor(item)
				if p == uuid.Nil {
					return nil
				}
				return effects.DealDamage{Source: item.SourceCardID, Target: p, Amount: 1}.Apply(effects.NewContext(g, item))
			}),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}: Prevent the next 1 damage that would be dealt by this artifact this turn.",
			Purpose: effects.PreventsDamage(),
			Cost:    effects.ManaCost("{2}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ref, zone, ok := g.DamageSourceRefLocked(item.SourceCardID)
				if !ok || zone != game.ZoneBattlefield || effects.NewContext(g, item).IsNewSourceObject(item.SourceCardID) {
					return nil
				}
				g.PreventDamageFromSourceThisTurnForEffect(game.DamageShield{
					EffectSource: item.SourceCardID,
					Controller:   item.Controller,
					Source:       ref,
					SourceZone:   zone,
					Amount:       1,
					Label:        "Barbed Wire — prevent the next 1 damage it would deal",
				})
				return nil
			},
		}},
	})
}
