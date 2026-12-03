package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Jund — Plane — Alara (March of the Machine Commander, S82 gap7 f002,
// #6479):
//
//	"Whenever a player casts a creature spell that's black, red, or green,
//	 it gains devour 5. (As that creature enters, you may sacrifice any
//	 number of creatures. It enters with five times that many +1/+1
//	 counters on it.)
//	 Whenever chaos ensues, create two 1/1 red Goblin creature tokens."
//
// A plane (ADR 0216 §6), read from the command zone while it is face up (CR
// 901.7). The first ability triggers for any player's cast of a creature
// spell that is black, red and/or green as it was cast; as it resolves the
// spell gains the token "devour 5" (ThatSpellGains, a layer-6 record pinned
// to that spell), so a spell countered first gains nothing (CR 400.7). The
// permanent it becomes keeps it (CR 400.7a), even if the plane has been
// planeswalked away from by then, and the engine's entry look-ahead turns it
// into devour's sacrifice choice for the spell's controller as it enters
// (game/devour_keyword.go, CR 702.82a). The chaos ability (CR 311.7) makes
// the printed Goblins for the planar controller.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9aa94de8-b114-4479-a771-c7bc0297be58",
		Name:         "Jund",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 2},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Kind != game.EventCast {
					return false
				}
				spell, ok := g.LookupCardForEffect(ev.CardID)
				return ok && spell.IsCreature() &&
					(spell.HasColor(source.TextColor("B")) || spell.HasColor(source.TextColor("R")) || spell.HasColor(source.TextColor("G")))
			}, "Jund — that creature spell gains devour 5",
				effects.Do(effects.ThatSpellGains{Keywords: []string{game.GrantedDevourToken(5)}})),
			effects.WheneverChaosEnsues("Jund — create two 1/1 red Goblin creature tokens",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 red Goblin"), N: 2})),
		},
	})
}
