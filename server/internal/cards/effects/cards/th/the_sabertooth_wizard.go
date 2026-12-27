package cardsth

import (
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Sabertooth Wizard — Legendary Creature — Squirrel Wizard {2}{B}{G},
// 3/2 (unk):
//
//	"Each legendary creature you control gets +1/+1 for each legendary
//	 creature you control whose name begins with "The."
//	 Whenever The Sabertooth Wizard attacks, mill cards equal to its power.
//	 Then choose a creature or planeswalker card in your graveyard whose
//	 name begins with "The." You may pay {W}{U}{B}{R}{G}. If you do, return
//	 it to the battlefield. If you don't, return it to your hand. If you
//	 can't choose a creature card this way, create a Treasure token."
//
// Built under the owner's Q23 reading (docs/rulings/un-readings.md,
// #6479): "If you can't choose a creature card this way" is read
// literally. You get a Treasure when, after the mill, your graveyard holds
// no creature card whose name begins with "The"; a planeswalker card may
// still be chosen and returned. A name begins with "The" when its first
// word is "The" (The Sabertooth Wizard, The Ur-Dragon), not Thelonite.
//
// The attack trigger mills its power (its last known power if it has
// left, CR 608.2h), then asks for the one card (the choice is required
// when there is one), then offers {W}{U}{B}{R}{G}: paid, the card returns
// to the battlefield; not paid (or unpayable), to your hand. The Treasure
// follows the return, as printed; whether it is owed was settled as the
// card was chosen and rides the prompts as data.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "374e71f6-a667-4a07-98c4-e1d4598acffd",
		Name:            "The Sabertooth Wizard",
		Completeness:    effects.CompletenessFull,
		CaveatIsReading: true,
		Caveats:         []string{"You get the Treasure only if, after milling, your graveyard has no creature card whose name begins with \"The\"; a planeswalker card can still be chosen and returned."},
		Static: []game.StaticAbility{{
			Label:    "Each legendary creature you control gets +1/+1 for each legendary creature you control whose name begins with \"The.\"",
			Layer:    game.Layer7PT,
			SubLayer: game.SubLayer7C_Modify,
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return source != nil && target.Controller == source.Controller &&
					target.IsCreature() && target.HasSupertype("legendary")
			},
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				if g == nil || g.Battlefield == nil || source == nil {
					return
				}
				n := 0
				for i := range g.Battlefield.Cards {
					o := &g.Battlefield.Cards[i]
					if o.Controller == source.Controller && o.IsCreature() && o.HasSupertype("legendary") && NameBeginsWithThe(o.Name) {
						n++
					}
				}
				c.Power += n
				c.Toughness += n
			},
		}},
		Triggered: []game.TriggeredAbility{
			// The mill is declared as counted from its power (#8706); what it
			// returns is not declared.
			effects.TriggerWithPurpose(effects.WheneverThisAttacks("The Sabertooth Wizard — mill cards equal to its power, then choose a creature or planeswalker card in your graveyard whose name begins with \"The\"; you may pay {W}{U}{B}{R}{G} to return it to the battlefield, else to your hand; with no creature card to choose, create a Treasure",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					you := item.Controller
					if err := (effects.MillCards{Player: you, N: effects.SourcePowerNow(ctx)}).Apply(ctx); err != nil {
						return err
					}
					var candidates []uuid.UUID
					creature := false
					if p := g.PlayerByIDForEffect(you); p != nil {
						for _, c := range p.Graveyard.Cards {
							if !NameBeginsWithThe(c.Name) || (!c.IsCreature() && !c.IsPlaneswalker()) {
								continue
							}
							candidates = append(candidates, c.InstanceID)
							creature = creature || c.IsCreature()
						}
					}
					if len(candidates) == 0 {
						return effects.CreateToken{Template: effects.TreasureToken(), N: 1}.Apply(ctx)
					}
					owed := uuid.Nil
					if !creature {
						owed = item.SourceCardID
					}
					g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
						Chooser:  you,
						Source:   item.SourceCardID,
						Question: "The Sabertooth Wizard — choose a creature or planeswalker card in your graveyard whose name begins with \"The\"",
						Cards:    candidates,
						Min:      1,
						Max:      1,
						ThenKey:  sabertoothChose,
						LiveZone: game.ZoneGraveyard,
						Carry:    []uuid.UUID{owed},
						Asked:    game.NewAskedItem(item),
					})
					return nil
				}),
				game.Purpose{Fires: game.FiresSelfAttacks, SelfMillsCounted: game.MillCountSourcePower}),
		},
	})
}

// NameBeginsWithThe is "whose name begins with 'The'": the name's first
// word is "The".
func NameBeginsWithThe(name string) bool {
	return name == "The" || strings.HasPrefix(name, "The ")
}

// sabertoothChose offers {W}{U}{B}{R}{G} for the chosen card. Carry[0] is
// the Treasure marker: non-nil when no creature card could be chosen.
var sabertoothChose = game.RegisterChooseCardsThen("choose-cards/the-sabertooth-wizard-return", func(g *game.Game, r game.CardsChosen) error {
	owed := uuid.Nil
	if len(r.Carry) > 0 {
		owed = r.Carry[0]
	}
	ctx := effects.KeyedContext(g, r.Chooser, r.Source)
	if r.Asked != nil {
		ctx = effects.NewContext(g, r.Asked)
	}
	if len(r.Picked) == 0 {
		return sabertoothTreasure(ctx, owed)
	}
	return effects.MayPay{
		Chooser:  r.Chooser,
		Cost:     "{W}{U}{B}{R}{G}",
		Question: "The Sabertooth Wizard — pay {W}{U}{B}{R}{G} to return it to the battlefield? (If you don't, it returns to your hand.)",
		Then:     sabertoothReturn,
		Carry:    []uuid.UUID{r.Picked[0], owed},
	}.Apply(ctx)
})

// sabertoothReturn is the payment's answer: paid, the card returns to the
// battlefield; not, to its owner's hand. Then the Treasure, if owed.
var sabertoothReturn = effects.PayUnlessBranches("pay-unless/the-sabertooth-wizard-return",
	func(ctx *effects.Context, r game.PayUnlessAnswer) error {
		return sabertoothReturnTo(ctx, r.Carry, game.ZoneBattlefield)
	},
	func(ctx *effects.Context, r game.PayUnlessAnswer) error {
		return sabertoothReturnTo(ctx, r.Carry, game.ZoneHand)
	})

func sabertoothReturnTo(ctx *effects.Context, carry []uuid.UUID, dest game.ZoneKind) error {
	if len(carry) < 2 {
		return nil
	}
	if z := ctx.Game.FindCardZoneForEffect(carry[0]); z != nil && z.Kind == game.ZoneGraveyard {
		if err := (effects.ReturnFromGraveyard{Target: carry[0], Dest: dest}).Apply(ctx); err != nil {
			return err
		}
	}
	return sabertoothTreasure(ctx, carry[1])
}

func sabertoothTreasure(ctx *effects.Context, owed uuid.UUID) error {
	if owed == uuid.Nil {
		return nil
	}
	return effects.CreateToken{Template: effects.TreasureToken(), N: 1}.Apply(ctx)
}
