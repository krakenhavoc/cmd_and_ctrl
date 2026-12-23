package cardsg

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Garruk the Slayer — Legendary Planeswalker — Garruk, loyalty 20 (Magic Player
// Rewards promos, #6479):
//
//	"0: Put a 2/2 green Wolf creature token onto the battlefield.
//	 +4: Target Wolf creature gets +1/+0 and gains deathtouch until end of turn.
//	 −10: Destroy target creature. Put loyalty counters on Garruk the Slayer
//	 equal to that creature's toughness.
//	 −25: Destroy all creatures Garruk the Slayer doesn't control."
//
// The −10 reads the creature's toughness as it stands before it is destroyed
// (CR 608.2h: the same number as its last-known toughness), puts the counters
// on Garruk whether or not the creature was destroyed, and does nothing for
// Garruk if he has left the battlefield. The −25 reaches every creature not
// controlled by Garruk's controller, as one simultaneous event.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "640c1743-3ad6-46ae-87d1-4d7fbe6a8ff4",
		Name:            "Garruk the Slayer",
		Completeness:    effects.CompletenessFull,
		StartingLoyalty: 20,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "0: Put a 2/2 green Wolf creature token onto the battlefield.",
				Cost:    effects.LoyaltyCost(0),
				Purpose: game.Purpose{Tokens: 1},
				Effect:  effects.Do(effects.CreateToken{Template: effects.TokenCard("2/2 green Wolf"), N: 1}),
			},
			{
				Label:   "+4: Target Wolf creature gets +1/+0 and gains deathtouch until end of turn.",
				Cost:    effects.LoyaltyCost(4),
				Targets: effects.TargetCreature("target Wolf creature", effects.HasSubtype("Wolf")),
				Purpose: effects.ForTargets(effects.BenefitUntilEOT(0, 1, 0, "deathtouch")),
				Effect: effects.Do(effects.OnTheTargetCard(func(ctx *effects.Context, id uuid.UUID) error {
					return effects.UntilEndOfTurn(ctx, id, nil, "Garruk the Slayer — +1/+0 and deathtouch", game.ModifyPTMod(1, 0), game.AddKeywordsMod("deathtouch"))
				})),
			},
			{
				Label:   "−10: Destroy target creature. Put loyalty counters on Garruk the Slayer equal to that creature's toughness.",
				Cost:    effects.LoyaltyCost(-10),
				Targets: effects.TargetCreature("target creature"),
				Effect:  garrukSlayerDestroy,
				Purpose: game.Purpose{DestroysTarget: true},
			},
			{
				Label:   "−25: Destroy all creatures Garruk the Slayer doesn't control.",
				Cost:    effects.LoyaltyCost(-25),
				Purpose: game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDestroy, Partial: true}},
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.DestroyAllMatching{Match: effects.And(effects.Creature(), effects.OpponentControls())}.Apply(effects.NewContext(g, item))
				},
			},
		},
	})
}

func garrukSlayerDestroy(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	t, ok := ctx.ClauseTarget(0)
	if !ok || t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
		return nil
	}
	if err := (effects.DestroyTarget{Target: t.ID}).Apply(ctx); err != nil {
		return err
	}
	// The creature's toughness as it last existed (CR 608.2h): live if it
	// survived, its last-known value if it left.
	toughness := effects.DepartedCreatureToughness(g, t.ID)
	if toughness <= 0 || !effects.B09SourceStillOnBattlefield(g, item) {
		return nil
	}
	return effects.AddCounter{Target: ctx.Source(), Kind: game.CounterLoyalty, N: toughness}.Apply(ctx)
}
