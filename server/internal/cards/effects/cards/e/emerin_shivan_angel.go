package cardse

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Emerin, Shivan Angel — Legendary Creature — Angel Dragon {4}{R}{W}, 4/5
// (Unknown Event, S82 gap7 f056, #6479):
//
//	"Angels and Dragons you control have flying, lifelink, ward 2, and "{R}:
//	 This creature gets +1/+0 until end of turn."
//	 Whenever you sacrifice a Treasure, you gain 2 life.
//	 Whenever Emerin deals combat damage to a player while saddled, create two
//	 Treasure tokens.
//	 Saddle 4"
//
// The static is a layer-6 grant over every Angel and Dragon its controller
// controls, Emerin included: flying and lifelink as keywords, and the ward
// trigger and the pump as one ability bundle. The Treasure trigger reads the
// sacrifice by its controller of a permanent that was a Treasure as it left
// (Astrid Peth's reading). The saddled rider is the saddled designation
// (Saddle, CR 702.171) read as the damage is dealt.
//
// No simplification.
func init() {
	const grant = "emerin-shivan-angel/angels-and-dragons"
	angelsAndDragons := func(target *game.Card, _ *game.Game, source *game.Card) bool {
		return target.Controller == source.Controller && target.IsCreature() && (target.HasSubtype(source.TextSubtype("Angel")) || target.HasSubtype(source.TextSubtype("Dragon")))
	}
	effects.Register(effects.Spec{
		OracleID:     "626b0f06-60bb-4683-97c2-4732cf5d9c28",
		Name:         "Emerin, Shivan Angel",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:       grant,
			Triggered: []game.TriggeredAbility{effects.Ward(effects.WardMana("{2}"), "Emerin, Shivan Angel — ward {2}")},
			Activated: []effects.ActivatedAbility{{
				Label:   "{R}: This creature gets +1/+0 until end of turn.",
				Purpose: game.Purpose{Answers: game.AnswerPump, Pump: &game.Pump{Power: 1}},
				Cost:    effects.ManaCost("{R}"),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.BoostUntilEOT{Target: ctx.Source(), Power: 1, Label: "Emerin, Shivan Angel — +1/+0"}.Apply(ctx)
				},
			}},
			Text: "Ward {2}. {R}: This creature gets +1/+0 until end of turn.",
		}},
		Static: []game.StaticAbility{
			effects.Labelled(effects.B16GrantKeywords(angelsAndDragons, "flying", "lifelink"), "Angels and Dragons you control have flying and lifelink."),
			effects.Labelled(effects.GrantAbilities(angelsAndDragons, grant), "Angels and Dragons you control have ward {2} and \"{R}: This creature gets +1/+0 until end of turn.\""),
		},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventSacrifice, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Actor != source.Controller || ev.CardID == uuid.Nil {
					return false
				}
				c, ok := g.LookupCardForEffect(ev.CardID)
				return ok && c.HasSubtype("Treasure")
			}, "Emerin, Shivan Angel — you gain 2 life", effects.Do(effects.GainLife{Amount: 2})),
			effects.On(game.EventDealDamage, effects.AllOf(effects.ThisDealtCombatDamageToAPlayer, func(_ game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return effects.IsSaddledSource(source)
			}), "Emerin, Shivan Angel — create two Treasure tokens", effects.Do(effects.CreateToken{Template: effects.TreasureToken(), N: 2})),
		},
		Activated: []effects.ActivatedAbility{effects.Saddle(4)},
	})
}
