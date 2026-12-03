package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Kiora, the Tide's Fury — Legendary Planeswalker — Kiora {3}{U}, loyalty 4
// (Jumpstart: Historic Horizons 2021 digital, Arena Alchemy; #6479):
//
//	"+1: Conjure a card named Kraken Hatchling into your hand.
//	 +1: Untap target creature or land. Prevent all damage that would be dealt
//	 to and dealt by that permanent until your next turn.
//	 −3: You may sacrifice a Kraken. If you do, create an 8/8 blue Kraken
//	 creature token."
//
// The second +1 untaps the target and, if it is still that object, shields it
// both ways until your next turn (CR 615, the Maze of Ith shape). The −3 asks
// at resolution which Kraken to sacrifice, over every Kraken the controller has
// then (the "may" is a floor of zero), and the token only follows a Kraken that
// really went.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6918a8b7-ced8-4f32-8780-69dfc8b9d11b",
		Name:         "Kiora, the Tide's Fury",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:  "+1: Conjure a card named Kraken Hatchling into your hand.",
				Cost:   effects.LoyaltyCost(1),
				Effect: effects.Do(effects.CheckConjure("Kiora, the Tide's Fury", effects.Conjure{Names: []string{"Kraken Hatchling"}, Zone: game.ZoneHand})),
			},
			{
				Label:   "+1: Untap target creature or land. Prevent all damage that would be dealt to and dealt by that permanent until your next turn.",
				Cost:    effects.LoyaltyCost(1),
				Targets: effects.TargetPermanent("target creature or land", effects.Or(effects.Creature(), effects.Land())),
				Effect:  kioraTidesFuryUntapAndShield,
			},
			{
				Label: "−3: You may sacrifice a Kraken. If you do, create an 8/8 blue Kraken creature token.",
				Cost:  effects.LoyaltyCost(-3),
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.MaySacrificeOne(g, item, "Kiora, the Tide's Fury — sacrifice a Kraken to create an 8/8 blue Kraken?",
						effects.Subtype("Kraken"), false, kioraTidesFurySacrificedKraken)
				},
			},
		},
	})
}

// kioraTidesFuryUntapAndShield is the second +1. The shield is made only for a
// target that is still legal, and is pinned to the object it is now.
func kioraTidesFuryUntapAndShield(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	id, ok := effects.B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	if err := (effects.UntapTarget{Target: id}).Apply(ctx); err != nil {
		return err
	}
	return effects.PreventDamageFromSource{
		Protect: effects.ShieldObject(id), AndDealtBy: true, UntilYourNextTurn: true,
		Label: "Kiora, the Tide's Fury — prevent all damage dealt to and dealt by that permanent until your next turn",
	}.Apply(ctx)
}

// kioraTidesFurySacrificedKraken is "if you do, create an 8/8 blue Kraken
// creature token". An on-disk key: never renamed, never reused.
var kioraTidesFurySacrificedKraken = effects.RegisterSacrificedOne("prompt-run/kiora-the-tides-fury-kraken", func(ctx *effects.Context, _ uuid.UUID) error {
	return effects.CreateToken{Template: effects.TokenCard("8/8 blue Kraken"), N: 1}.Apply(ctx)
})
