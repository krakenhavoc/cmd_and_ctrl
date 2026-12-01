package cardskr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Leviathan — Creature — Leviathan {5}{U}{U}{U}{U}, 10/10 (The Dark, S82 OLD
// b863, #5638):
//
//	"Trample
//	 This creature enters tapped and doesn't untap during your untap step.
//	 At the beginning of your upkeep, you may sacrifice two Islands. If you do,
//	 untap this creature.
//	 This creature can't attack unless you sacrifice two Islands. (This cost is
//	 paid as attackers are declared.)"
//
// The entry is the CR 614 tapped replacement, and the untap restriction is
// Battered Golem's. The upkeep line is Giant Opportunity's "you may sacrifice
// two Foods" with Islands: the controller is asked as the trigger resolves,
// with a floor of zero for the "may" and a set rule of none or exactly two; the
// two go through the one sacrifice path, and only then is the Leviathan
// untapped, if it is still the creature the trigger came from. With fewer than
// two Islands nobody is asked. The attack cost is #6190's AttackTax: the player
// names two Islands as the attack is declared and they are sacrificed then
// (CR 508.1h), so an attack that is not paid for is not declared.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:              "d8c49932-9b4f-4cb0-a7e9-4b7eb12203ee",
		Name:                  "Leviathan",
		Completeness:          effects.CompletenessFull,
		PrintedKeywords:       []string{"trample"},
		Replacements:          []game.ReplacementEffect{effects.SelfEntersTapped()},
		UntapStepRestrictions: []game.UntapStepRestriction{effects.DoesntUntapDuringYourUntapStep()},
		AttackTaxes:           []game.AttackTax{effects.CantAttackUnlessYouSacrificeN(2, "two Islands", effects.HasSubtype("Island"))},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Leviathan — you may sacrifice two Islands. If you do, untap it",
				func(g *game.Game, item *game.StackItem) error {
					if !effects.SourceIsStillThisPermanent(g, item) {
						return nil
					}
					if len(effects.PermanentsControlledByMatching(g, item.Controller, effects.HasSubtype("Island"))) < 2 {
						return nil
					}
					return effects.ChoosePermanents{
						Question: "Leviathan — you may sacrifice two Islands. If you do, untap it",
						Candidates: func(g *game.Game, of uuid.UUID) ([]uuid.UUID, int, int) {
							return effects.PermanentsControlledByMatching(g, of, effects.HasSubtype("Island")), 0, 2
						},
						Keyed: leviathanSacrificed,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// leviathanSacrificed is the sacrifice of two Islands and the untap after it.
// An on-disk key: never renamed, never reused.
var leviathanSacrificed = effects.RegisterPermanentsPick("leviathan/sacrifice-two-islands", effects.PermanentsDef{
	Validate:  func(picked []game.Card) bool { return len(picked) == 0 || len(picked) == 2 },
	Sacrifice: true,
	Then: func(ctx *effects.Context, picked game.PromptedPicks) error {
		if picked.Count() != 2 || !effects.OnBattlefield(ctx.Game, ctx.Source()) {
			return nil
		}
		return effects.UntapTarget{Target: ctx.Source()}.Apply(ctx)
	},
})
