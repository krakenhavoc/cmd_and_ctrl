package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// "Lifetime" Pass Holder — {B} Creature — Zombie Guest 2/1 (Unfinity, S82
// #6479):
//
//	"This creature enters tapped.
//	 When this creature dies, open an Attraction.
//	 Whenever you roll to visit your Attractions, if you roll a 6, you may
//	 return this card from your graveyard to the battlefield."
//
// The third ability works from the graveyard (CR 113.6k; Bloodghast's shape):
// the roll to visit announces its result (game.EventRollToVisit), the "if" is
// the intervening clause (CR 603.4) and is read off that event, and the
// "may" is asked as the ability goes on the stack. The card comes back as a
// new object and enters tapped again.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7bf6f13a-3c90-4bda-bc84-e026828bf4d1",
		Name:         "\"Lifetime\" Pass Holder",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.SelfEntersTapped()},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisDies("\"Lifetime\" Pass Holder — open an Attraction", effects.OpenAnAttraction),
			effects.Optional(effects.InGraveyard(effects.On(game.EventRollToVisit,
				func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
					return ev.Actor == source.Controller && ev.Amount == 6
				},
				"\"Lifetime\" Pass Holder — return it from your graveyard to the battlefield",
				effects.ReturnThisCardFromYourGraveyard)),
				"\"Lifetime\" Pass Holder — return it to the battlefield?"),
		},
	})
}
