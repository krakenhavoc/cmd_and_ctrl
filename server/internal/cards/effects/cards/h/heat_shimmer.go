package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Heat Shimmer — Sorcery {2}{R} (Special Guests, S82 BNS):
//
//	"Create a token that's a copy of target creature, except it has haste
//	 and 'At the beginning of the end step, exile this token.'"
//
// Electroduplicate's body (TokenCopyWithHasteAndGrant) on any creature, with
// an exile in place of the sacrifice. Haste and the quoted trigger are part
// of the copying process (CR 707.9a), so both are copiable values of the
// token; the trigger is the token's own, not a delayed trigger of the spell.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5c80d39e-f3af-4d24-bca0-19f0bd0f5082",
		Name:         "Heat Shimmer",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Purpose:      effects.ForTargets(effects.TokenCopyTarget(0)), // #8072
		Grants:       []effects.AbilityGrant{effects.ExileThisTokenAtEndStepGrant(heatShimmerGrant, "Heat Shimmer — exile this token")},
		OnResolve:    effects.TokenCopyWithHasteAndGrant(heatShimmerGrant),
	})
}

// heatShimmerGrant is the key of the granted exile trigger, an on-disk identity.
const heatShimmerGrant = "heat-shimmer/exile-this-token"
