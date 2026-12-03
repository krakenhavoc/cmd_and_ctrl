package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Effluence Devourer — Creature — Crocodile {B}{R}{G}, 4/3 (Alchemy: Streets
// of New Capenna, S82 GAP7 f129, #6479):
//
//	"Whenever you sacrifice Effluence Devourer or another creature, it
//	 perpetually gains '{2}, Exile this card from your graveyard: Create an X/X
//	 green Ooze creature token, where X is this card's power. Activate only as
//	 a sorcery.'
//	 Blitz {B}{R}{G} (If you cast this spell for its blitz cost, it gains haste
//	 and 'When this creature dies, draw a card.' Sacrifice it at the beginning
//	 of the next end step.)"
//
// The gained ability is a bundle this card registers (ADR 0093), granted
// perpetually (S7-04) to the sacrificed card: the sacrifice event fires before
// the creature leaves, so the trigger gives the grant to the card as it now
// lies in the graveyard (a token, which ceases to exist, gets nothing, and a
// card that has left the graveyard is a new object and gets nothing, CR 400.7).
// A perpetual grant is on offer from the graveyard (game.abilityGrantsOf), where
// this one functions: its X is the exiled card's own power, with its perpetual
// changes. A blitzed Devourer sacrificed at the end step triggers it too.
//
// No simplification.
func init() {
	const key = "effluence-devourer/ooze-from-graveyard"
	effects.Register(effects.Spec{
		OracleID:         "2a097ff7-6ae3-4773-8bbc-7c827075d92e",
		Name:             "Effluence Devourer",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Blitz("{B}{R}{G}")},
		Grants: []effects.AbilityGrant{{
			Key:  key,
			Zone: game.ZoneGraveyard,
			Activated: []effects.ActivatedAbility{{
				Label:        "{2}, Exile this card from your graveyard: Create an X/X green Ooze creature token, where X is this card's power. Activate only as a sorcery.",
				Cost:         effects.Plus(effects.ManaCost("{2}"), effects.ExileThis()),
				Zones:        []game.ZoneKind{game.ZoneGraveyard},
				SorcerySpeed: true,
				Effect:       effluenceDevourerOoze,
			}},
			Text: "{2}, Exile this card from your graveyard: Create an X/X green Ooze creature token, where X is this card's power. Activate only as a sorcery.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventSacrifice, effects.JmpB1YouSacrificedACreature,
				"Effluence Devourer — it perpetually gains \"{2}, Exile this card from your graveyard: Create an X/X green Ooze creature token, where X is this card's power. Activate only as a sorcery.\"",
				func(g *game.Game, item *game.StackItem) error {
					id := item.Trigger.Event.CardID
					z := g.FindCardZoneForEffect(id)
					if z == nil || z.Kind != game.ZoneGraveyard {
						return nil
					}
					return effects.PerpetuallyModifyCard(effects.NewContext(g, item), id, game.GrantAbilitiesMod(key))
				}),
		},
	})
}

// effluenceDevourerOoze creates the X/X Ooze, X the exiled card's power.
func effluenceDevourerOoze(g *game.Game, item *game.StackItem) error {
	x := 0
	if c, ok := g.LookupCardForEffect(item.SourceCardID); ok {
		x = c.Effective().Power
	}
	if x < 0 {
		x = 0
	}
	return effects.CreateToken{Controller: item.Controller, Template: game.Card{
		Name:      "Ooze",
		TypeLine:  "Token Creature — Ooze",
		Colors:    []string{"G"},
		Power:     x,
		Toughness: x,
	}, N: 1}.Apply(effects.NewContext(g, item))
}
