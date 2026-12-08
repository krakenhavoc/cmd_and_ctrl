package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/deck"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Your Favorite Missing Character — Legendary Creature {3}, 2/2 (Unknown
// Event playtest; S82 GAP10 batch j025, seam S10-01, owner answer Q28 (b),
// #6479):
//
//	"During deckbuilding, choose any two colors, up to three creature types,
//	 a new name, and one of the following abilities for this card to have.
//	 • When this creature enters, put a +1/+1 counter on target creature or
//	   a lore counter on target Saga you control.
//	 • At the beginning of your upkeep, surveil 1.
//	 • Equip costs you pay cost {1} less.
//	 • Whenever you cast a noncreature spell, this creature deals 1 damage
//	   to each opponent."
//
// Every choice is the deck's (S9-07): its owner writes it in the deck text
// before the game, "{choice: W, U, Elf, Wizard, name=Sir Fluffington,
// surveil}", and nobody types anything at the table (Q28 (b)). The name is
// letters and spaces, at most deck.FavoriteCharacterNameMax characters. The
// seated card is what was chosen in every zone (deck/deck_choices_seat.go):
// its name, its two colours (and colour identity), its creature types, and
// the chosen ability, one of the four bundles below granted as a copiable
// value.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d0908840-684a-40fe-a066-88f0f97d010c",
		Name:         "Your Favorite Missing Character",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{
			{
				Key:  deck.FavoriteCharacterCounterGrant,
				Text: "When this creature enters, put a +1/+1 counter on target creature or a lore counter on target Saga you control.",
				Triggered: []game.TriggeredAbility{
					effects.Targeting(effects.WhenThisEnters("Your Favorite Missing Character — put a +1/+1 counter on target creature or a lore counter on target Saga you control",
						func(g *game.Game, item *game.StackItem) error {
							ctx := effects.NewContext(g, item)
							t, ok := effects.FirstLegalTarget(ctx)
							if !ok {
								return nil
							}
							c, ok := effects.BattlefieldCardForEffect(g, t.ID)
							if !ok {
								return nil
							}
							if c.IsCreature() {
								return effects.AddCounter{Target: t.ID, Kind: game.CounterPlusOne, N: 1}.Apply(ctx)
							}
							return effects.AddCounter{Target: t.ID, Kind: game.CounterLore, N: 1}.Apply(ctx)
						}),
						effects.TargetPermanent("target creature or Saga you control", effects.Or(effects.Creature(), effects.And(effects.Subtype("Saga"), effects.YouControl())))),
				},
			},
			{
				Key:  deck.FavoriteCharacterSurveilGrant,
				Text: "At the beginning of your upkeep, surveil 1.",
				Triggered: []game.TriggeredAbility{
					effects.AtYourStep(game.StepUpkeep, "Your Favorite Missing Character — surveil 1", effects.Do(effects.Surveil{N: 1})),
				},
			},
			{
				Key:           deck.FavoriteCharacterEquipGrant,
				Text:          "Equip costs you pay cost {1} less.",
				CostModifiers: []game.CostModifier{effects.EquipAbilitiesYouActivateCostLess(1, "Equip costs you pay cost {1} less.")},
			},
			{
				Key:  deck.FavoriteCharacterDamageGrant,
				Text: "Whenever you cast a noncreature spell, this creature deals 1 damage to each opponent.",
				Triggered: []game.TriggeredAbility{
					effects.WheneverYouCast(effects.Noncreature(), "Your Favorite Missing Character — this creature deals 1 damage to each opponent",
						effects.Do(effects.DamageEachOpponent{N: 1})),
				},
			},
		},
	})
}
