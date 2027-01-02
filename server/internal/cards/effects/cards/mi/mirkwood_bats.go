package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mirkwood Bats — Creature — Bat {3}{B}, 2/3 (EDHREC rank 227):
//
//	"Flying
//	 Whenever you create or sacrifice a token, each opponent loses
//	 1 life."
//
// The token deck's Blood Artist: a Treasure made and a Treasure
// cracked is two drains, and a wide token board sacrificed to an
// altar is a lethal one. Both halves are real, and neither targets:
//
//   - "Create" watches EventTokenCreated, which CreateTokenForEffect
//     emits once per token with the controller in Actor — so a
//     five-token Krenko activation is five triggers, as printed.
//   - "Sacrifice" watches EventSacrifice, emitted BEFORE the zone
//     move (see events.go), so the sacrificed permanent is still
//     findable and its Token type line still readable. A token
//     that dies to damage or a wrath is not sacrificed and does not
//     trigger; a token sacrificed as a mana-ability cost (a cracked
//     Treasure) does.
//
// Life loss, not damage: no prevention or damage doubling applies.
//
// What one firing drains is TokenDeathLoseLifeEachOpponent 1 (#10411),
// as Nadier's Nightblade's is: a nontoken's death pays nothing here.
// The row says DeathPayoffTokensOnly for the same reason (#9480).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "0636b6c3-0662-420a-b30d-f0a14e7c512d",
		Name:            "Mirkwood Bats",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.OnAny([]game.EventKind{game.EventTokenCreated, game.EventSacrifice}, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Actor != source.Controller {
					return false
				}
				switch ev.Kind {
				case game.EventTokenCreated:
					return true
				case game.EventSacrifice:
					c, ok := g.LookupCardForEffect(ev.CardID)
					return ok && effects.IsToken(c)
				}
				return false
			}, "Mirkwood Bats — each opponent loses 1 life", effects.Do(effects.EachOpponentLosesLife{N: 1})), game.Purpose{DeathPayoff: true, DeathPayoffTokensOnly: true, TokenDeathLoseLifeEachOpponent: 1}),
		},
	})
}
