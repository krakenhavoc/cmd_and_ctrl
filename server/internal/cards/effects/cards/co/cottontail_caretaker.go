package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cottontail Caretaker — Creature — Rabbit Citizen {1}{W}, 2/2 (Alchemy:
// Bloomburrow, S82 GAP8 g006, #6479):
//
//	"When Cottontail Caretaker enters, choose a white creature card in your
//	 hand. That card perpetually gains offspring {1}."
//
// The gained offspring is a bundle this card registers (ADR 0093), granted
// perpetually (S7-04): an optional additional cost of the card's own wherever
// it is cast from (S8-02, game/perpetual_self_costs.go), keyed
// effects.GrantedOffspringKey, so paying it makes the 1/1 token copy as the
// creature enters (CR 702.175a).
//
// No simplification.
func init() {
	const key = "cottontail-caretaker/offspring"
	then := effects.Gap7FirstPickThen("choose-cards/cottontail-caretaker-offspring", effects.Gap7PerpetualMods("Cottontail Caretaker", game.GrantAbilitiesMod(key)))
	effects.Register(effects.Spec{
		OracleID:     "cc13770c-72bc-4a77-97ef-a021dbaeb9f9",
		Name:         "Cottontail Caretaker",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: key,
			SelfOptionalCosts: []game.AdditionalCost{{
				Optional: true,
				Key:      effects.GrantedOffspringKey,
				ManaCost: "{1}",
				Label:    "Offspring {1}",
			}},
			Text: "Offspring {1}",
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Cottontail Caretaker — choose a white creature card in your hand; it perpetually gains offspring {1}",
				func(g *game.Game, item *game.StackItem) error {
					white := effects.NewContext(g, item).TextColor("W")
					return effects.Gap8ChooseInHand(g, item, "Cottontail Caretaker — choose a white creature card in your hand", then,
						func(c game.Card) bool { return c.IsCreature() && c.HasColor(white) })
				}),
		},
	})
}
