package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Johan — Legendary Creature — Human Wizard {3}{R}{G}{W}, 5/4 (Legends, S82
// OLD batch 878, #5639):
//
//	"At the beginning of combat on your turn, you may have Johan gain
//	 'Johan can't attack' until end of combat. If you do, attacking doesn't
//	 cause creatures you control to tap this combat if Johan is untapped."
//
// One trigger; as it resolves you are asked. Yes, while Johan is still the
// permanent that triggered (CR 400.7), gives him the can't-attack
// restriction until end of combat (CR 511.3) and registers the engine's
// attacking-doesn't-tap record for you this combat
// (game.AttackingDoesntTapThisCombatForEffect, CR 508.1f), keyed to Johan:
// it covers your attackers only while Johan is untapped as they are
// declared. It does not grant vigilance (CR 702.20b): an effect that reads
// the keyword does not see it. No, or Johan gone, does nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ad33ada7-4f89-4cab-88db-1f4d024baa36",
		Name:         "Johan",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtBeginningOfYourCombat("Johan — you may have Johan gain \"Johan can't attack\" until end of combat; if you do, attacking doesn't cause creatures you control to tap this combat if Johan is untapped",
				func(g *game.Game, item *game.StackItem) error {
					ref, ok := g.PermanentRefForEffect(item.SourceCardID)
					if !ok || effects.SourceIsNewObject(g, item) {
						return nil
					}
					_, err := g.QueueConfirmKeyedForEffect(game.ConfirmPrompt{
						Chooser:      item.Controller,
						Source:       item.SourceCardID,
						Question:     "Johan — have Johan gain \"Johan can't attack\" until end of combat? If you do, attacking doesn't cause creatures you control to tap this combat while Johan is untapped.",
						AcceptLabel:  "Johan can't attack",
						DeclineLabel: "Don't",
						Objects:      []game.ObjectRef{ref},
					}, johanAnswer, nil)
					return err
				}),
		},
	})
}

// johanAnswer is the yes/no. An on-disk key: never renamed, never reused.
var johanAnswer = game.RegisterConfirmThen("confirm/s82-seam-johan-cant-attack", func(g *game.Game, r game.ConfirmAnswer) error {
	if !r.Accepted || len(r.Objects) != 1 {
		return nil
	}
	ref, ok := g.PermanentRefForEffect(r.Objects[0].ID)
	if !ok || ref.Epoch != r.Objects[0].Epoch {
		return nil
	}
	d, ok := g.UntilEndOfCombatDuration()
	if !ok {
		return nil
	}
	johan := ref.ID
	ctx := effects.KeyedContext(g, r.Chooser, r.Source)
	if err := (effects.ScopedEffectFor{
		Target:   johan,
		Mods:     []game.Mod{game.AddRestrictionsMod(game.CantAttack)},
		Duration: g.PinnedTo(d, johan),
		Label:    "Johan — can't attack until end of combat",
	}).Apply(ctx); err != nil {
		return err
	}
	g.AttackingDoesntTapThisCombatForEffect(johan, r.Chooser, johan, "Johan — attacking doesn't cause your creatures to tap this combat")
	return nil
})
