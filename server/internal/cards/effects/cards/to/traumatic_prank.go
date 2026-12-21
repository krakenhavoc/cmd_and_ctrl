package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Traumatic Prank — Sorcery {2}{R} (Alchemy: Streets of New Capenna, S82 GAP7
// f130, #6479):
//
//	"Gain control of target creature until end of turn. Untap that creature.
//	 It perpetually gains haste, "This creature can't block," and "At the
//	 beginning of your upkeep, this creature deals 1 damage to you.""
//
// The theft, the untap and the perpetual changes are applied in that order to
// the same creature card (S7-04): haste is the card's perpetual keyword; the
// two abilities are bundles this card registers (ADR 0093). "You" in the upkeep
// ability is the creature's controller at that upkeep, so after the creature
// goes home it hurts its owner. The damage is dealt by the creature.
//
// No simplification.
func init() {
	const (
		cantBlock = "traumatic-prank/cant-block"
		upkeep    = "traumatic-prank/upkeep-damage"
	)
	effects.Register(effects.Spec{
		OracleID:     "a7b28e04-7a82-43cc-b14e-6f1bc1cf0adb",
		Name:         "Traumatic Prank",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue, Targets: game.ForTargets(effects.ThreatensTarget(0))},
		Targets:      effects.TargetCreature("target creature"),
		Grants: []effects.AbilityGrant{
			{Key: cantBlock, Static: []game.StaticAbility{effects.RestrictSelf(game.CantBlock)}, Text: "This creature can't block."},
			{
				Key: upkeep,
				Triggered: []game.TriggeredAbility{
					effects.AtYourUpkeep("This creature — it deals 1 damage to you", func(g *game.Game, item *game.StackItem) error {
						return effects.DealDamage{Source: item.SourceCardID, Target: item.Controller, Amount: 1}.Apply(effects.NewContext(g, item))
					}),
				},
				Text: "At the beginning of your upkeep, this creature deals 1 damage to you.",
			},
		},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			t, ok := ctx.ClauseTarget(0)
			if !ok || t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
				return nil
			}
			if err := (effects.GainControl{Target: t.ID, Duration: effects.DurationUntilEndOfTurn(ctx), Label: "Traumatic Prank — gain control until end of turn"}).Apply(ctx); err != nil {
				return err
			}
			if err := (effects.UntapTarget{Target: t.ID}).Apply(ctx); err != nil {
				return err
			}
			if err := ctx.Game.GainKeywordPerpetuallyForEffect(t.ID, "haste"); err != nil {
				return err
			}
			return effects.PerpetuallyModifyCard(ctx, t.ID, game.GrantAbilitiesMod(cantBlock), game.GrantAbilitiesMod(upkeep))
		},
	})
}
