package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Niv-Mizzet, Parun — Legendary Creature — Dragon Wizard
// {U}{U}{U}{R}{R}{R}, 5/5:
//
//	"This spell can't be countered.
//	 Flying
//	 Whenever you draw a card, Niv-Mizzet deals 1 damage to any
//	 target.
//	 Whenever a player casts an instant or sorcery spell, you draw a
//	 card."
//
// The Firemind's draw ping with the tap ability traded for the second
// half of the loop: every instant or sorcery anyone casts draws you a
// card, and every card drawn is a ping. The cast trigger goes on the
// stack above the spell, so the draw — and its ping — resolve first.
// Each drawn card is its own trigger with its own "any target" pick.
// "Can't be countered" is the S23 rider, honoured at the counter
// choke point.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "33666a98-812f-4892-9f8d-33e0cbecc340",
		Name:            "Niv-Mizzet, Parun",
		Completeness:    effects.CompletenessFull,
		CantBeCountered: true,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			{
				Watches:   []game.EventKind{game.EventDrawCard},
				DrawWatch: game.DrawWatch{YouDraw: true},
				AppliesTo: effects.ByYou,
				Targets:   effects.TargetAny(),
				Purpose:   game.Purpose{Fires: game.FiresYouDraw, Targets: game.ForTargets(effects.DamageToTarget(0, 1))},
				Key:       "Niv-Mizzet, Parun — deal 1 damage to any target",
				Effect:    effects.SourceDealsDamageToEachLegalTarget(1),
			},
			// The purpose names the draw the bot's own instants and
			// sorceries set off (#10339), so its library clock counts
			// them; an opponent's cast draws it a card too, which no row
			// declares.
			effects.TriggerWithPurpose(effects.On(game.EventCast, effects.AnyPlayerCastAnInstantOrSorcery, "Niv-Mizzet, Parun — draw a card", effects.Do(effects.DrawCards{N: 1})),
				game.Purpose{Fires: game.FiresYouCast, CastSpells: game.CastPayoffInstantOrSorcery, Draws: 1}),
		},
	})
}
