package cardsg

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Garruk, Wrath of the Wilds — Legendary Planeswalker — Garruk {2}{G}{G}, loyalty
// 4 (Alchemy: Innistrad: Midnight Hunt, Arena; S82 gap7 batch f210, #6479):
//
//	"+1: Choose a creature card in your hand. It perpetually gets +1/+1 and
//	 perpetually gains "This spell costs {1} less to cast."
//	 −1: Draft a card from Garruk, Wrath of the Wilds's spellbook and put it
//	 onto the battlefield.
//	 −6: Until end of turn, creatures you control get +3/+3 and gain trample."
//
// The first asks the controller which creature card of their hand (one is not a
// choice and asks nothing), as the ability resolves, and records one perpetual
// change (S7-04) of two parts on that card: +1/+1 and the cost reduction, which
// the cast pricer reads in every zone (game.PerpetualCostLessMod). The second is
// the S7-18 draft (spellbooks.go) into the battlefield. The third is a team pump
// over the creatures you control as it resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "5967ced4-fd2b-4434-8747-7335c2bec201",
		Name:            "Garruk, Wrath of the Wilds",
		Completeness:    effects.CompletenessFull,
		StartingLoyalty: 4,
		Activated: []effects.ActivatedAbility{
			{
				Label:  "+1: Choose a creature card in your hand. It perpetually gets +1/+1 and perpetually gains \"This spell costs {1} less to cast.\"",
				Cost:   effects.LoyaltyCost(1),
				Effect: effects.Do(effects.Instruction(garrukChooseCreatureCard)),
			},
			{
				Label:  "−1: Draft a card from Garruk, Wrath of the Wilds's spellbook and put it onto the battlefield.",
				Cost:   effects.LoyaltyCost(-1),
				Effect: effects.Do(effects.DraftFromSpellbook{Book: effects.CheckSpellbook("Garruk, Wrath of the Wilds"), Zone: game.ZoneBattlefield}),
			},
			{
				Label: "−6: Until end of turn, creatures you control get +3/+3 and gain trample.",
				Cost:  effects.LoyaltyCost(-6),
				Effect: effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					return effects.UntilEndOfTurn(ctx, uuid.Nil, effects.And(effects.Creature(), effects.YouControl()),
						"Garruk, Wrath of the Wilds — +3/+3 and trample", game.ModifyPTMod(3, 3), game.AddKeywordsMod("trample"))
				})),
			},
		},
	})
}

// garrukChooseCreatureCard offers the creature cards in the controller's hand.
func garrukChooseCreatureCard(ctx *effects.Context) error {
	var opts []game.ChoiceOption
	p := ctx.Game.PlayerByIDForEffect(ctx.Controller())
	if p == nil || p.Hand == nil {
		return nil
	}
	for _, c := range p.Hand.Cards {
		if c.HasCardType("creature") {
			opts = append(opts, game.ChoiceOption{Label: c.PublicName(), Cards: []uuid.UUID{c.InstanceID}})
		}
	}
	switch len(opts) {
	case 0:
		return nil
	case 1:
		return garrukBuff(ctx, opts[0].Cards[0])
	}
	return effects.PickOption{
		Question: "Garruk, Wrath of the Wilds — choose a creature card in your hand",
		Options:  opts,
		ThenKey:  garrukPicked,
	}.Apply(ctx)
}

// garrukPicked applies the perpetual change to the chosen card. An on-disk key:
// never renamed, never reused.
var garrukPicked = effects.OptionPickThen("option-pick/garruk-wrath-of-the-wilds-creature", func(ctx *effects.Context, r game.OptionPicked) error {
	if r.Option == nil || len(r.Option.Cards) == 0 {
		return nil
	}
	return garrukBuff(ctx, r.Option.Cards[0])
})

func garrukBuff(ctx *effects.Context, id uuid.UUID) error {
	if z := ctx.Game.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneHand {
		return nil
	}
	return effects.PerpetuallyModifyCard(ctx, id, game.ModifyPTMod(1, 1), game.PerpetualCostLessMod(1))
}
