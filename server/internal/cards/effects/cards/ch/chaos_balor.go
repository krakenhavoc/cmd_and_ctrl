package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Chaos Balor — Creature — Demon {3}{R}{R}, 4/5 (Alchemy: Baldur's Gate,
// S82 GAP7 f113, #6479):
//
//	"Flying
//	 Whenever Chaos Balor attacks or dies, choose two. Each mode must target
//	 a different player.
//	 • Target player discards all the cards in their hand, then seeks that
//	   many nonland cards.
//	 • Chaos Balor deals 2 damage to target player and they create two
//	   Treasure tokens.
//	 • Chaos Balor deals 2 damage to each creature target player controls.
//	   Those creatures perpetually get +2/+0."
//
// Balor's shape (one ability with two conditions, a modal trigger with
// every target Distinct, CR 700.2 / 603.3c), with exactly two bullets
// chosen. The first discards the whole hand (counting what really went)
// and then seeks that many nonland cards (S7-03: random nonland cards from
// the library into the hand, fewer when the library has fewer); the second
// is 2 damage then that player makes two Treasures; the third deals 2 damage
// to each creature the player controls as it resolves and those creatures
// perpetually get +2/+0 (S7-04). The damage is dealt by this creature,
// last-known information if it has died (CR 608.2h).
//
// No simplification.
func init() {
	targetPlayer := func() *game.TargetSpec {
		return effects.Distinct(effects.TargetPlayer("target player"))
	}
	trigger := effects.OnAny([]game.EventKind{game.EventAttack, game.EventLTB},
		func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
			return effects.AttackDeclared(ev, source) || effects.CardDied(ev, source)
		},
		"Chaos Balor — choose two; each mode must target a different player",
		func(*game.Game, *game.StackItem) error { return nil })
	trigger.Purpose.HitsUntargetedPermanents = true
	trigger.Modes = effects.ChooseN("Choose two", 2, 2,
		effects.ModeDoing("Target player discards all the cards in their hand, then seeks that many nonland cards.", targetPlayer(), effects.Gap7ChaosBalorDiscardSeek),
		effects.ModeDoing("Chaos Balor deals 2 damage to target player and they create two Treasure tokens.", targetPlayer(), effects.Gap7ChaosBalorDamageTreasures),
		effects.ModeDoing("Chaos Balor deals 2 damage to each creature target player controls. Those creatures perpetually get +2/+0.", targetPlayer(), effects.Gap7ChaosBalorDamageCreatures),
	)
	effects.Register(effects.Spec{
		OracleID:        "4128793c-fb21-4aa6-810b-1794c1fcc60b",
		Name:            "Chaos Balor",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered:       []game.TriggeredAbility{trigger},
	})
}
