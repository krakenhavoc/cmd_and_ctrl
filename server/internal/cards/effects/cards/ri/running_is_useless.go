package cardsri

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Running Is Useless — Scheme (Duskmourn Commander, GAP7 batch f217, seam
// S7-19, #6479):
//
//	"When you set this scheme in motion, choose any number of creatures with
//	 different mana values. Destroy those creatures."
//
// Nothing is targeted: as the ability resolves the archenemy picks any number
// of creatures on the battlefield (any controller's, their own included) whose
// mana values are all different, a set rule checked on every answer; the picks
// are destroyed together. A pick that has left the battlefield is skipped.
//
// No simplification.
func init() {
	const name = "Running Is Useless"
	effects.Register(effects.Spec{
		OracleID:     "a1c77622-79eb-4643-a568-7b2b1e9b6397",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion(name+" — choose any number of creatures with different mana values; destroy them",
				func(g *game.Game, item *game.StackItem) error {
					var ids []uuid.UUID
					for _, c := range g.BattlefieldCardsForEffect() {
						if c.IsCreature() {
							ids = append(ids, c.InstanceID)
						}
					}
					if len(ids) == 0 {
						return nil
					}
					g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
						Chooser:    item.Controller,
						FromPlayer: item.Controller,
						Source:     item.SourceCardID,
						Question:   name + " — choose any number of creatures with different mana values to destroy",
						Cards:      ids,
						Min:        0,
						Max:        len(ids),
						Zone:       game.ZoneBattlefield,
						ThenKey:    runningIsUselessDestroy,
						LiveZone:   game.ZoneBattlefield,
						AnyOwner:   true,
						Asked:      game.NewAskedItem(item),
					})
					return nil
				}),
		},
	})
}

// runningIsUselessDestroy destroys the picked creatures, with the set rule
// "different mana values". An on-disk key: never renamed, never reused.
var runningIsUselessDestroy = effects.AskedPickRule("choose-cards/running-is-useless-destroy", effects.F217AllDifferentManaValues,
	func(ctx *effects.Context, r game.CardsChosen) error {
		for _, id := range r.Picked {
			if z := ctx.Game.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneBattlefield {
				continue
			}
			if err := (effects.DestroyTarget{Target: id}).Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	})
