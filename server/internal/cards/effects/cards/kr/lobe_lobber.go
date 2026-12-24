package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

const lobeLobberGrant = "lobe-lobber/ping"

// Lobe Lobber — Artifact — Equipment {2} (Unstable, S82 gap7 f027):
//
//	"Equipped creature has "{T}: This creature deals 1 damage to target
//	 player or planeswalker. Roll a six-sided die. On a 5 or higher, untap
//	 it."
//	 Equip {2}"
//
// An ADR 0093 grant: the quoted ability is the creature's own, so the damage
// is the creature's and the {T} cost keeps CR 302.6. The die is rolled after
// the damage; "untap it" is the creature, if the result (with the roll's
// modifier, CR 706.2) is at least 5.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7671f563-dca5-480e-8454-211907e8e809",
		Name:         "Lobe Lobber",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: lobeLobberGrant,
			Activated: []effects.ActivatedAbility{{
				Label:   "{T}: This creature deals 1 damage to target player or planeswalker. Roll a six-sided die. On a 5 or higher, untap it.",
				Cost:    effects.TapCost(),
				Targets: effects.TargetPlayerOrPlaneswalker(),
				Purpose: effects.ForTargets(effects.DamageToTarget(0, 1)),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if legal := ctx.LegalTargets(); len(legal) > 0 {
						if err := (effects.DealDamage{Source: ctx.Source(), Target: legal[0].ID, Amount: 1}).Apply(ctx); err != nil {
							return err
						}
					}
					return effects.RollDice{Sides: 6, N: 1, Then: lobeLobberRolled}.Apply(ctx)
				},
			}},
			Text: "{T}: This creature deals 1 damage to target player or planeswalker. Roll a six-sided die. On a 5 or higher, untap it.",
		}},
		Static:    []game.StaticAbility{effects.GrantAbilitiesToAttached(lobeLobberGrant)},
		Activated: []effects.ActivatedAbility{effects.EquipAbility("{2}")},
	})
}

// lobeLobberRolled untaps the creature on a 5 or higher. An on-disk key.
var lobeLobberRolled = effects.CardTail("dice/lobe-lobber-untap", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Rolls) == 0 || effects.DiceResult(o) < 5 || !effects.OnBattlefield(ctx.Game, ctx.Source()) {
		return nil
	}
	return effects.UntapTarget{Target: ctx.Source()}.Apply(ctx)
})
