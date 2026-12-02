package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Most Dangerous Gamer — Legendary Creature — Human Gamer Guest
// {2}{B}{G}, 2/2 (Unfinity):
//
//	"Deathtouch
//	 Whenever The Most Dangerous Gamer enters or attacks, open an
//	 Attraction.
//	 Whenever you open an Attraction, put a +1/+1 counter on The Most
//	 Dangerous Gamer.
//	 Whenever you claim the prize of an Attraction, destroy target
//	 permanent."
//
// "Enters or attacks" is one ability with two conditions (CR 603.2).
// "Whenever you open an Attraction" watches EventAttractionOpened, which
// the engine announces only for an Attraction that really entered (CR
// 701.51c), so the counter it puts on the Gamer includes the one this
// card's own open made. "Whenever you claim the prize" watches
// EventClaimPrize, announced by a card as it claims (CR 702.159b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "dcb9337b-d5fd-4cd2-a41f-900d170a5ded",
		Name:            "The Most Dangerous Gamer",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"deathtouch"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEntersOrAttacks("The Most Dangerous Gamer — open an Attraction", effects.OpenAnAttraction),
			effects.On(game.EventAttractionOpened, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return ev.Actor == source.Controller
			}, "The Most Dangerous Gamer — put a +1/+1 counter on it", effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1})),
			effects.Targeting(
				effects.On(game.EventClaimPrize, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
					return ev.Actor == source.Controller
				}, "The Most Dangerous Gamer — destroy target permanent", effects.DestroyFirstLegalTarget),
				effects.TargetPermanent("target permanent"),
			),
		},
	})
}
