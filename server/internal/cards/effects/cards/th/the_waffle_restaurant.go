package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Waffle Restaurant — Legendary Land (Unknown Event, S82 GAP10 j012,
// seam S10-11 on owner answer Q24 (a), #6479):
//
//	"The Waffle Restaurant can be your commander. If it is, your deck can
//	 contain any basic land cards and cards of any color identity that can
//	 create Food tokens.
//	 {T}: Add {C}.
//	 {3}, {T}: Target opponent gains control of any number of Foods you
//	 control. You draw that many cards and create that many Treasure
//	 tokens."
//
// "Can be your commander" is the land-commander seam (Spec.LandCommander,
// Q24 (a)): as a commander it may be played from the command zone as the
// turn's land play, paying its commander tax. The deck rule is read off its
// text by the deck checker (deck.commanderDeckRules): its colour identity is
// the colourless one CR 903.4 gives it (it prints no coloured mana symbol),
// basic lands are allowed, and so is any card that can create Food tokens,
// whose text instructs a player to create one or which Scryfall's all_parts
// links to a Food token (seam S10-11).
//
// The {3} ability targets an opponent as it is activated. As it resolves the
// controller chooses any number of Foods they control (zero included); the
// opponent gains control of each for good (CR 611.2a: no duration), and the
// controller draws that many cards and creates that many Treasure tokens,
// counting the Foods that changed control.
//
// No simplification.
func init() {
	const name = "The Waffle Restaurant"
	effects.Register(effects.Spec{
		OracleID:      "a9b72adf-61a4-41ea-85b3-b92f243ca545",
		Name:          name,
		Completeness:  effects.CompletenessFull,
		LandCommander: true,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{C}",
			Label:    "Add {C}",
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}, {T}: Target opponent gains control of any number of Foods you control. You draw that many cards and create that many Treasure tokens.",
			Cost:    game.AbilityCost{Mana: "{3}", Tap: true},
			Targets: effects.TargetPlayer("target opponent", effects.Opponent()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				if effects.OpponentTarget(ctx) == uuid.Nil {
					return nil
				}
				var foods []uuid.UUID
				for _, c := range g.BattlefieldCardsForEffect() {
					if c.Controller == item.Controller && effects.SubtypeFor(g, item.Controller, c, ctx.TextSubtype("Food")) {
						foods = append(foods, c.InstanceID)
					}
				}
				if len(foods) == 0 {
					return nil
				}
				g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
					Chooser:  item.Controller,
					Source:   item.SourceCardID,
					Question: name + " — choose any number of Foods you control; target opponent gains control of them",
					Cards:    foods,
					Min:      0,
					Max:      len(foods),
					LiveZone: game.ZoneBattlefield,
					ThenKey:  waffleRestaurantFoodsChosen,
					Asked:    game.NewAskedItem(item),
				})
				return nil
			},
		}},
	})
}

// waffleRestaurantFoodsChosen gives the chosen Foods to the targeted
// opponent, then draws and makes Treasures for each that changed control. An
// on-disk key: never renamed, never reused.
var waffleRestaurantFoodsChosen = effects.AskedPick("choose-cards/the-waffle-restaurant-foods", func(ctx *effects.Context, r game.CardsChosen) error {
	opp := effects.OpponentTarget(ctx)
	if !r.Answered || len(r.Picked) == 0 || opp == uuid.Nil {
		return nil
	}
	n := 0
	for _, id := range r.Picked {
		if ctx.Game.GainControlForEffect(ctx.Source(), id, opp, game.IndefiniteDuration(),
			"The Waffle Restaurant — gains control of a Food") {
			n++
		}
	}
	if n == 0 {
		return nil
	}
	if err := (effects.DrawCards{Player: ctx.Controller(), N: n}).Apply(ctx); err != nil {
		return err
	}
	return effects.CreateToken{Template: effects.TreasureToken(), N: n, Controller: ctx.Controller()}.Apply(ctx)
})
