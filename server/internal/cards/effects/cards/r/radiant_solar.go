package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Radiant Solar — Creature — Angel {5}{W}, 3/6:
//
//	"Flying, lifelink
//	 Whenever this creature or another nontoken creature you control
//	 enters, venture into the dungeon.
//	 {W}, Discard this card: Venture into the dungeon and you gain 3
//	 life."
//
// The last ability is activated from the hand (Channel's shape: Zones
// hand, DiscardSelf), at instant speed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "21a86dcd-03e3-409b-b214-5feed07db584",
		Name:         "Radiant Solar",
		Completeness: effects.CompletenessFull,
		// #8338: it ventures into the dungeon once.
		Purpose:         game.Purpose{Ventures: 1},
		PrintedKeywords: []string{"flying", "lifelink"},
		Triggered: []game.TriggeredAbility{
			// #8338: each other nontoken creature's entering ventures
			// once too; its own is the card's Ventures above.
			effects.TriggerWithPurpose(effects.On(game.EventETB, radiantSolarEntered, effects.VentureLabel("Radiant Solar"), effects.Venture),
				game.Purpose{Fires: game.FiresCreatureEnters, Ventures: 1}),
		},
		Activated: []effects.ActivatedAbility{{
			Label: "{W}, Discard this card: Venture into the dungeon and you gain 3 life.",
			// #8338: the discard ventures once; the bot charges the
			// card it throws away (venture_hand_row.go).
			Purpose: game.Purpose{Answers: game.AnswerValue, Ventures: 1},
			Cost:    game.AbilityCost{Mana: "{W}", DiscardSelf: true},
			Zones:   []game.ZoneKind{game.ZoneHand},
			Effect:  effects.Venturing(effects.GainLife{Amount: 3}),
		}},
	})
}

// radiantSolarEntered is "this creature or another nontoken creature
// you control enters".
func radiantSolarEntered(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
	if source == nil {
		return false
	}
	if ev.CardID == source.InstanceID {
		return true
	}
	if !effects.AnotherCreatureEnteredUnderYourControl(ev, source, lki, g) {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && !effects.IsToken(c)
}
