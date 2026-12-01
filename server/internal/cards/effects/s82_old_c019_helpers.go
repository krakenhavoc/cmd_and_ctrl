package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_c019_helpers.go — shared shapes of the GAP4 batch c019 cards
// (#5574, #5578). A file of its own, so concurrent batches never collide.

// CounterOnTheModesTarget is "put a <kind> counter on target <thing>" as a modal
// bullet's body (Energy Chamber's charge-counter bullet): the counter goes on the
// target the option announced, if it is still legal (CR 608.2b). It is
// PlusOneCounterOnTheModesTarget for any kind.
func CounterOnTheModesTarget(kind string) func(item *game.StackItem, ctx *Context, occ int) error {
	return func(_ *game.StackItem, ctx *Context, occ int) error {
		t, ok := ModeTarget(ctx, occ)
		if !ok {
			return nil
		}
		return AddCounter{Target: t.ID, Kind: kind, N: 1}.Apply(ctx)
	}
}

// PrintedC019Triskelavite is Triskelavus's Triskelavite token: a colorless
// 1/1 artifact creature with flying (the Commander 2013 token), carrying the
// ability Triskelavus gives it, "Sacrifice this token: This token deals 1
// damage to any target." The damage is dealt by the token as it last existed
// (CR 608.2h).
func PrintedC019Triskelavite() TokenTemplate {
	return TokenTemplate{
		Slug: "triskelavite-sacrifice-ping",
		Card: game.Card{
			Name:      "Triskelavite",
			TypeLine:  "Token Artifact Creature — Triskelavite",
			Power:     1,
			Toughness: 1,
			Keywords:  []string{"flying"},
		},
		Activated: []game.ActivatedAbilityShape{{
			Label:   "Sacrifice this token: This token deals 1 damage to any target.",
			Cost:    game.AbilityCost{SacrificeSelf: true},
			Targets: TargetAny(),
			Purpose: ForTargets(DamageToTarget(0, 1)),
			Effect:  DealDamageToTheTarget(1),
		}},
		Text: "Flying\nSacrifice this token: This token deals 1 damage to any target.",
	}
}

// C019TriskelaviteToken is Triskelavus's token for CreateToken.
func C019TriskelaviteToken() game.Card { return TokenFromCatalog(PrintedC019Triskelavite) }
