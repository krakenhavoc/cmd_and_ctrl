package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Soulcatcher — Creature — Bird Soldier {1}{W}, 1/1 (Eternal Masters, S82 gap
// batch c011, #5542):
//
//	"Flying
//	 Whenever a creature with flying dies, put a +1/+1 counter on this
//	 creature."
//
// Any player's creature with flying, judged as it last existed on the
// battlefield (CR 603.10a: the layered view at the moment it died, so a
// creature that only had flying from an effect counts). Soulcatcher's own
// death triggers nothing, since it is not on the battlefield to receive the
// counter.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "2480e56e-365c-4656-9364-25408e896ac4",
		Name:            "Soulcatcher",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventLTB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if !effects.AnotherCreatureDied(ev, source, game.Characteristic{}, g) {
					return false
				}
				info, ok := g.LastKnownPermanentForEffect(ev.CardID)
				return ok && effects.HasKeywordWord(info.Characteristic.Abilities, "flying")
			}, "Soulcatcher — put a +1/+1 counter on it", effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1})),
		},
	})
}
