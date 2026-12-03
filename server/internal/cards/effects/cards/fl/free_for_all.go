package cardsfl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Free-for-All — Enchantment {3}{U} (Unglued, gap7 f047, #6479):
//
//	"When this enchantment enters, exile all creatures face down.
//	 At the beginning of each player's upkeep, that player chooses a card
//	 exiled with this enchantment at random and puts it onto the battlefield.
//	 When this enchantment leaves the battlefield, put all cards exiled with
//	 it into their owners' graveyards."
//
// Every creature, whoever controls it, is exiled face down (CR 406.3a: nobody
// may look at it) and linked to this object (CR 607.2a); a token ceases to
// exist. At each player's upkeep that player gets one of the linked cards at
// random (the table picks it, not the player: "chooses ... at random") and
// puts it onto the battlefield under their control, whoever owns it. The leave
// trigger finds the linked cards through the object's last-known record and
// puts them into their owners' graveyards (Duplicity's).
//
// No simplification.
func init() {
	const name = "Free-for-All"
	effects.Register(effects.Spec{
		OracleID:     "ee0f8b3d-5c40-43e0-9ed7-9963831a1013",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepExile}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters(name+" — exile all creatures face down", func(g *game.Game, item *game.StackItem) error {
				var ids []uuid.UUID
				for _, c := range g.BattlefieldCardsForEffect() {
					if c.IsCreature() {
						ids = append(ids, c.InstanceID)
					}
				}
				for _, id := range ids {
					if _, err := g.ExileFaceDownLinkedForEffect(item.SourceCardID, item.Controller, id); err != nil {
						return err
					}
				}
				return nil
			}),
			effects.AtEachUpkeep(name+" — that player puts a card exiled with this enchantment, chosen at random, onto the battlefield",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil {
						return nil
					}
					player := item.Trigger.Event.Actor
					ctx := effects.NewContext(g, item)
					ref, ok := ctx.SourceRef()
					if !ok || player == uuid.Nil {
						return nil
					}
					var ids []uuid.UUID
					for _, c := range g.ExiledWithForEffect(game.PermissionCardRef(ref)) {
						ids = append(ids, c.InstanceID)
					}
					picked := effects.RandomPick(ctx, ids, 1)
					if len(picked) == 0 {
						return nil
					}
					return effects.ReturnFromExileTogether{Targets: picked, Controller: player}.Apply(ctx)
				}),
			effects.WhenThisLeaves(name+" — put all cards exiled with it into their owners' graveyards", effects.S82OldB761ExiledWithToGraveyards),
		},
	})
}
