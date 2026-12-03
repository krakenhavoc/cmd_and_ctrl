package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Molten Impact — Sorcery {1}{R} (Alchemy: Neon Dynasty, S82 GAP7 f098,
// #6479):
//
//	"This sorcery deals 4 damage to target creature or planeswalker. If
//	 excess damage was dealt this way, note that excess damage, then you get
//	 a one-time boon with "When you cast an instant or sorcery spell, this
//	 boon deals damage equal to the noted number to target creature or
//	 planeswalker an opponent controls.""
//
// Mephit's Enthusiasm's shape: the excess is CR 120.10's, read after the
// damage (S82MomB12DealDamageWithExcess); the noted number rides the boon
// (CreateEmblemWithNumberForEffect) and the boon's one trigger reads it as it
// triggers, so two boons keep their own numbers. The boon's trigger has its
// own target, an opponent's creature or planeswalker, and the boon (not the
// sorcery) is the damage's source. No excess, no boon.
//
// No simplification.
func init() {
	const label = "Molten Impact boon — this boon deals damage equal to the noted number to target creature or planeswalker an opponent controls"
	trigger := effects.On(game.EventCast, effects.YouCast(effects.Or(effects.Instant(), effects.Sorcery())), label, func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		t, ok := ctx.ClauseTarget(0)
		if !ok || t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) || item.Params.Amount <= 0 {
			return nil
		}
		return effects.DealDamage{Source: item.SourceCardID, Target: t.ID, Amount: item.Params.Amount}.Apply(ctx)
	})
	trigger.Build = func(_ game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		if source != nil {
			item.Params.Amount = source.ChosenNumber
		}
		return item
	}
	trigger = effects.Targeting(trigger, effects.TargetPermanent("target creature or planeswalker an opponent controls",
		effects.Or(effects.Creature(), effects.Planeswalker()), effects.OpponentControls()))
	effects.Register(effects.Spec{
		OracleID:     "d419b184-3f2a-4287-937d-2218119ef743",
		Name:         "Molten Impact",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPermanent("target creature or planeswalker", effects.Or(effects.Creature(), effects.Planeswalker())),
		Purpose:      effects.ForTargets(effects.DamageToTarget(0, 4)),
		OnResolve:    effects.DamageThenBoonNotingExcess(4),
		Emblem: &effects.EmblemSpec{
			Label:     "Molten Impact boon",
			Text:      "When you cast an instant or sorcery spell, this boon deals damage equal to the noted number to target creature or planeswalker an opponent controls.",
			Boon:      true,
			Triggered: []game.TriggeredAbility{trigger},
		},
	})
}
