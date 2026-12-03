package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Benalish Partisan — Creature — Human Soldier {1}{W}, 1/2 (Alchemy:
// Jumpstart 2021, S82 GAP7 f115, #6479):
//
//	"Lifelink
//	 Whenever you cycle another card, you may pay {1}{W}. If you do, return
//	 Benalish Partisan from your graveyard to the battlefield tapped and it
//	 perpetually gets +1/+0.
//	 Cycling {1}{W}"
//
// A graveyard trigger (it works only from there, CR 113.6k) on each other
// card its owner cycles (Drannith Stinger's cycle event), with the "may
// pay" asked as the ability resolves. If the mana is paid and the card is
// still the same object in the graveyard (CR 400.7), it returns tapped and
// the +1/+0 is a perpetual change to the card (S7-04), so it stays through
// later deaths and returns.
//
// No simplification.
func init() {
	const label = "Benalish Partisan — you may pay {1}{W}; if you do, return it to the battlefield tapped and it perpetually gets +1/+0"
	effects.Register(effects.Spec{
		OracleID:        "c355180d-fa8f-452c-bca9-ab576d54fd47",
		Name:            "Benalish Partisan",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"lifelink"},
		Activated:       []effects.ActivatedAbility{effects.Cycling("{1}{W}")},
		Triggered: []game.TriggeredAbility{
			effects.InGraveyard(effects.On(game.EventCycle, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return ev.Kind == game.EventCycle && ev.Actor == source.Controller && ev.CardID != source.InstanceID
			}, label, effects.Gap7F115PartisanOffer)),
		},
	})
}
