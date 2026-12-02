package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Riftmarked Knight — Creature — Human Rebel Knight {1}{W}{W}, 2/2 (Time Spiral,
// #5595, S82 gap batch d084):
//
//	"Protection from black; flanking
//	 Suspend 3—{1}{W}{W}
//	 When the last time counter is removed from this card while it's exiled,
//	 create a 2/2 black Knight creature token with flanking, protection from
//	 white, and haste."
//
// Suspend 3 is Suspend (the free cast when the last counter comes off is the
// keyword's own trigger). The token trigger is its own, beside it: it watches
// any removal that takes the card's last time counter (Vanishing's reading of
// the counter event), works from exile, and fires once however many counters the
// removal took. Flanking is the engine's keyword trigger.
//
// No simplification.
func init() {
	token := effects.On(game.EventCounterPlaced, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		return ev.Target == source.InstanceID && ev.Label == game.CounterTime &&
			ev.Amount == 0 && g.CounterCountBeforeForEffect(ev) > 0
	}, "Riftmarked Knight — create a 2/2 black Knight creature token with flanking, protection from white, and haste",
		effects.Do(effects.CreateToken{Template: effects.TokenCard("2/2 black Knight with flanking, protection from white, and haste"), N: 1}))
	token.Zones = []game.ZoneKind{game.ZoneExile}
	effects.Register(effects.Spec{
		OracleID:        "a20093c6-b8b4-4051-808f-febd030f7fe4",
		Name:            "Riftmarked Knight",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"protection from black", game.KeywordFlanking},
		SpecialActions:  []game.SpecialAction{effects.Suspend(3, "{1}{W}{W}")},
		Purpose:         game.Purpose{Tokens: 1},
		Triggered:       []game.TriggeredAbility{token},
	})
}
