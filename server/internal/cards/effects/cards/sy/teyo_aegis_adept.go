package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Teyo, Aegis Adept — Legendary Planeswalker — Teyo {2}{W}{W}, loyalty 4
// (Alchemy: Jumpstart 2021 digital cards, S82 GAP8 g002, #6479):
//
//	"+1: Up to one target creature's base power perpetually becomes equal to
//	 its toughness. It perpetually gains "This creature can attack as though it
//	 didn't have defender."
//	 −2: Conjure a card named Lumbering Lightshield onto the battlefield.
//	 −6: You get an emblem with "At the beginning of your end step, return
//	 target white creature card from your graveyard to the battlefield. You
//	 gain life equal to its toughness.""
//
// The +1 reads the target's toughness as the ability resolves (layered, so
// counters and effects count) and records a perpetual base-power change (S7-04,
// layer 7b) beside the perpetual grant of the defender waiver (a layer-6 static
// in a grant bundle, as Platypus-Bear's own is), both following the card
// through every zone. The −2 conjures a catalog card onto the battlefield (the
// conjurer owns it). The emblem's trigger targets a white creature card in
// your graveyard as it goes on the stack; the life gained is the toughness the
// creature has once it has returned (CR 608.2h).
func init() {
	const grantKey = "teyo-aegis-adept/attack-despite-defender"
	const emblemText = "At the beginning of your end step, return target white creature card from your graveyard to the battlefield. You gain life equal to its toughness."
	conjure := effects.CheckConjure("Teyo, Aegis Adept", effects.Conjure{
		Names: []string{"Lumbering Lightshield"}, Zone: game.ZoneBattlefield,
	})
	effects.Register(effects.Spec{
		OracleID:        "9febfc66-2c2d-4a53-89eb-9650026abeed",
		Name:            "Teyo, Aegis Adept",
		Completeness:    effects.CompletenessFull,
		StartingLoyalty: 4,
		Grants: []effects.AbilityGrant{{
			Key: grantKey,
			Static: []game.StaticAbility{effects.DefenderWaiverStatic("This creature can attack as though it didn't have defender.",
				func(target *game.Card, g *game.Game, source *game.Card) bool {
					return target.IsCreature() && effects.SelfOnly(target, g, source)
				})},
			Text: "This creature can attack as though it didn't have defender.",
		}},
		Emblem: &effects.EmblemSpec{
			Label: "Teyo, Aegis Adept emblem",
			Text:  emblemText,
			Triggered: []game.TriggeredAbility{
				effects.Targeting(
					effects.AtYourEndStep("Teyo, Aegis Adept emblem — return target white creature card from your graveyard to the battlefield; you gain life equal to its toughness",
						teyoEmblemReturn),
					effects.TargetCardInGraveyard("target white creature card from your graveyard",
						effects.YouOwn(), effects.Creature(), effects.OfColor("W"))),
			},
		},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "+1: Up to one target creature's base power perpetually becomes equal to its toughness. It perpetually gains \"This creature can attack as though it didn't have defender.\"",
				Cost:    effects.LoyaltyCost(1),
				Targets: effects.TargetCreature("up to one target creature").WithCount(0, 1),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					id, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					c, ok := g.LookupCardForEffect(id)
					if !ok {
						return nil
					}
					return effects.PerpetuallyModifyCard(ctx, id, game.SetBasePowerMod(c.CurrentToughness()), game.GrantAbilitiesMod(grantKey))
				},
			},
			{
				Label: "−2: Conjure a card named Lumbering Lightshield onto the battlefield.",
				Cost:  effects.LoyaltyCost(-2),
				Effect: func(g *game.Game, item *game.StackItem) error {
					return conjure.Apply(effects.NewContext(g, item))
				},
			},
			{
				Label:  "−6: You get an emblem with \"" + emblemText + "\"",
				Cost:   effects.LoyaltyCost(-6),
				Effect: effects.Do(effects.CreateEmblem{}),
			},
		},
	})
}

// teyoEmblemReturn returns the target white creature card and gains life equal
// to its toughness.
func teyoEmblemReturn(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	id, ok := effects.B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	before, ok := g.LookupCardForEffect(id)
	if !ok {
		return nil
	}
	toughness := before.CurrentToughness()
	if err := (effects.ReturnFromGraveyard{Target: id, Dest: game.ZoneBattlefield, Controller: item.Controller}).Apply(ctx); err != nil {
		return err
	}
	if after, ok := g.LookupCardForEffect(id); ok && effects.OnBattlefield(g, id) {
		toughness = after.CurrentToughness()
	}
	if toughness <= 0 {
		return nil
	}
	return effects.GainLife{Player: item.Controller, Amount: toughness}.Apply(ctx)
}
