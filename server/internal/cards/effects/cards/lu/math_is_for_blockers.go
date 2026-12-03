package cardslu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Math is for Blockers — Sorcery {4}{R}{R} (Unknown Event playtest, gap7 f063,
// #6479):
//
//	"Damage can't be prevented this turn.
//	 Creatures you control have double strike, trample, and must attack if able
//	 until end of turn."
//
// Skullcrack's rule grant first (it covers damage from sources that do not exist
// yet, CR 611.2c, and lasts until cleanup), then Incite War's two clauses over the
// creatures you control: double strike and trample are a fixed set, the creatures
// you control as the spell resolves, because they change characteristics
// (CR 611.2c); "attack if able" changes none, so it is Incite War's attack
// requirement scoped to your creatures and reaches one that comes under your
// control later this turn (CR 508.1d).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1048c9f7-5b8f-4abd-be8c-881b58c97ec2",
		Name:         "Math is for Blockers",
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			if err := (effects.DamageCantBePreventedThisTurn{Label: "Math is for Blockers — damage can't be prevented this turn"}).Apply(ctx); err != nil {
				return err
			}
			if err := (effects.GrantKeywordUntilEOT{
				Match:    effects.And(effects.Creature(), effects.YouControl()),
				Keywords: []string{"double strike", "trample"},
				Label:    "Math is for Blockers — double strike and trample",
			}).Apply(ctx); err != nil {
				return err
			}
			ctx.Game.RegisterScopedRuleEffectForEffect(ctx.Source(), game.ScopeYourCreatures, ctx.Controller(),
				[]game.Mod{game.AddAttackRequirementMod(uuid.Nil)}, effects.DurationUntilEndOfTurn(ctx),
				"Math is for Blockers — creatures you control attack this turn if able")
			return nil
		},
	})
}
