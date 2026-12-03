package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Incessant Provocation — Sorcery {3}{R} (Alchemy: Baldur's Gate, S82
// GAP7 f114, #6479):
//
//	"Gain control of target creature until end of turn. Untap that
//	 creature. It gains haste until end of turn. It perpetually gains
//	 "This creature attacks each combat if able.""
//
// The threaten body Limits of Solidarity shares, then a perpetual grant
// (S7-04, game/perpetual.go): the quoted ability is a bundle this card
// registers (ADR 0093), given to the CARD, so it keeps attacking each
// combat after control returns and after any zone change. The
// requirement is AttacksEachCombat (CR 508.1d) with the creature as its
// own source, so a later "loses all abilities" takes it (CR 613.6).
//
// No simplification.
const incessantProvocationGrant = "incessant-provocation/attacks-each-combat"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "af069271-2806-489d-818c-565d57b10a26",
		Name:         "Incessant Provocation",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Grants: []effects.AbilityGrant{{
			Key:    incessantProvocationGrant,
			Static: []game.StaticAbility{effects.AttacksEachCombat()},
			Text:   "This creature attacks each combat if able.",
		}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			t, ok := ctx.ClauseTarget(0)
			if !ok || !ctx.IsTargetLegal(t) {
				return nil
			}
			if err := effects.StdB31Threaten(ctx, t, "Incessant Provocation"); err != nil {
				return err
			}
			return effects.PerpetuallyModifyCard(ctx, t.ID, game.GrantAbilitiesMod(incessantProvocationGrant))
		},
	})
}
