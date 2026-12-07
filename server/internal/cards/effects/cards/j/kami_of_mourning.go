package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Kami of Mourning — Creature — Spirit {2}{B}, 3/2 (Alchemy: Kamigawa, S82
// GAP8 g008, #6479):
//
//	"Whenever this creature enters, target creature you control or creature
//	 card in your graveyard perpetually gains 'Whenever a creature you control
//	 with greater mana value than this card dies, return this card from your
//	 graveyard to the battlefield tapped.'"
//
// The gained trigger is a graveyard bundle this card registers (ADR 0093),
// granted perpetually (S7-04): it watches from the graveyard alone (S8-02, the
// declared-zone harvest reads a card's perpetual grants), so a creature that
// gains it on the battlefield has it from the moment it is in the graveyard.
// "You" is the card's owner; the dead creature's mana value is read as it
// last existed.
//
// No simplification.
func init() {
	const key = "kami-of-mourning/return-from-graveyard"
	effects.Register(effects.Spec{
		OracleID:     "d6ad0500-2dae-4467-8ecb-194ad41b12b6",
		Name:         "Kami of Mourning",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:  key,
			Zone: game.ZoneGraveyard,
			Triggered: []game.TriggeredAbility{
				effects.InGraveyard(effects.On(game.EventLTB, func(ev game.Event, source *game.Card, c game.Characteristic, g *game.Game) bool {
					dead, ok := effects.DiedCreature(ev, g)
					return ok && effects.ACreatureYouControlDied(ev, source, c, g) && dead.ManaValue() > source.ManaValue()
				}, "Kami of Mourning's gift — return this card from your graveyard to the battlefield tapped",
					effects.Gap8ReturnThisFromGraveyardTapped)),
			},
			Text: "Whenever a creature you control with greater mana value than this card dies, return this card from your graveyard to the battlefield tapped.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Kami of Mourning — target creature you control or creature card in your graveyard perpetually gains a return-from-the-graveyard trigger",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					t, ok := effects.FirstLegalTarget(ctx)
					if !ok || t.Kind != game.TargetCard {
						return nil
					}
					return effects.PerpetuallyModifyCard(ctx, t.ID, game.GrantAbilitiesMod(key))
				}),
				effects.Gap8TargetCreatureYouControlOrCreatureCardInYourGraveyard()),
		},
	})
}
