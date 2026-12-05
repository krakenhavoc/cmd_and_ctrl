package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Lulu, Inspiring Hollyphant — Legendary Creature — Elephant Angel {2}{R}{W}, 2/4
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f087, #6479):
//
//	"Flying
//	 Whenever you attack with one or more other creatures with flying, create
//	 that many 1/1 white Soldier creature tokens that are tapped and attacking."
//
// The trigger is WheneverYouAttackWithOtherFlyers; the Soldiers are Basri Ket's
// tapped and attacking tokens (CreateTokensAttackingYourChoice): you choose what
// each attacks (CR 508.4), the defender the first flying attacker went at is
// offered first, and since they were never declared as attackers they trigger
// nothing that watches attacks, this ability included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "3695c512-3dc3-4a3d-8eae-33914c0c79db",
		Name:            "Lulu, Inspiring Hollyphant",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouAttackWithOtherFlyers("Lulu, Inspiring Hollyphant — create that many 1/1 white Soldier creature tokens that are tapped and attacking",
				func(g *game.Game, item *game.StackItem) error {
					return effects.CreateTokensAttackingYourChoice{
						Template: effects.TokenCard("1/1 white Soldier"),
						N:        effects.FlyingAttackers(item),
						Tapped:   true,
						Prefer:   effects.TriggerAttackTarget(item),
						Label:    "Lulu, Inspiring Hollyphant",
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
