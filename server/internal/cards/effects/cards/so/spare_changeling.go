package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Spare Changeling — Artifact Creature — Shapeshifter Treasure {1}{B/R},
// 1/1 (Unknown Event):
//
//	"Changeling
//	 {T}, Sacrifice this artifact: Add one mana of any color.
//	 Whenever you pay an additional cost while casting a spell, you may
//	 return this card from your graveyard to your hand."
//
// The last ability works from the graveyard (CR 113.6), where "you" is the
// card's owner. "You pay an additional cost while casting a spell" is the
// cast's S9-14 fact, Event.AdditionalCostPaid (CR 118.8: a mandatory or
// optional additional cost, a keyword one such as kicker or splice, or the
// commander tax, CR 903.8). A card no longer in the graveyard as the
// ability resolves is not returned (ReturnThisCardFromYourGraveyardToYourHand).
//
// No simplification.
func init() {
	t := effects.Optional(effects.On(game.EventCast, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
		return ev.AdditionalCostPaid && ev.Actor == source.Controller
	}, "Spare Changeling — you may return this card from your graveyard to your hand", effects.ReturnThisCardFromYourGraveyardToYourHand),
		"Spare Changeling — return this card from your graveyard to your hand?")
	t.Zones = []game.ZoneKind{game.ZoneGraveyard}
	effects.Register(effects.Spec{
		OracleID:        "4e3fc1a8-8510-4bec-9b5e-eb988ee9a7a4",
		Name:            "Spare Changeling",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"changeling"},
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true, Sacrifice: true},
			Produced: "{W|U|B|R|G}",
			Label:    "{T}, Sacrifice this artifact: Add one mana of any color",
		}},
		Triggered: []game.TriggeredAbility{t},
	})
}
