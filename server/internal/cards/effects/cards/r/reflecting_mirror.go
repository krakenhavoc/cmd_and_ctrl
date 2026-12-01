package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Reflecting Mirror — Artifact {4} (The Dark, #5638; S82 seam
// defined-x-from-board, #5458):
//
//	"{X}, {T}: Change the target of target spell with a single target if
//	 that target is you. The new target must be a player. X is twice the
//	 mana value of that spell."
//
// The target clause is Ricochet Trap's "target spell with a single target"
// (HasASingleTarget). "If that target is you" is a condition of the effect,
// not of the targeting: it is read as the ability resolves, and a spell whose
// single target is anything but the Mirror's controller keeps its target.
// The change is Rebound's (ChangeTargets with NewTargetPlayer): one target
// changes, the new target must be a player and legal for that spell (CR
// 115.7a), and the Mirror's controller chooses it; with no other legal
// player it stays.
//
// X is defined by the text (CR 107.3c): twice the mana value of the targeted
// spell, its announced X counted (CR 202.3e). The targets are announced
// before the total cost is determined (CR 602.2b through 601.2c and 601.2f),
// so the engine prices the activation off the spell it names
// (XIsTimesTheTargetSpellsManaValue).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2fb505c6-3d28-4b83-9820-4b9db64c8304",
		Name:         "Reflecting Mirror",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{X}, {T}: Change the target of target spell with a single target if that target is you. The new target must be a player. X is twice the mana value of that spell.",
			Purpose: game.Purpose{Answers: game.AnswerSurvive},
			Cost:    effects.Plus(effects.XIsTimesTheTargetSpellsManaValue(2), effects.TapCost()),
			Targets: effects.TargetSpell("target spell with a single target", effects.HasASingleTarget()),
			Effect:  reflectingMirrorResolve,
		}},
	})
}

// reflectingMirrorResolve changes the spell's target when, as the ability
// resolves, that spell still has a single target and it is the Mirror's
// controller.
func reflectingMirrorResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		spell := g.StackItemForEffect(t.ID)
		if spell == nil || len(spell.Targets) != 1 {
			return nil
		}
		if only := spell.Targets[0]; only.Kind != game.TargetPlayer || only.ID != ctx.Controller() {
			return nil
		}
		return effects.ChangeTargets{
			StackID:         t.ID,
			Policy:          game.RetargetChangeOne,
			Reason:          "Reflecting Mirror — choose a new target (a player)",
			NewTargetPlayer: true,
		}.Apply(ctx)
	}
	return nil
}
