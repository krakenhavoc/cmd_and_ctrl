package cardsap

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

const (
	b16AureliaDrawLabel   = "Aurelia, the Law Above — you draw a card (three or more attackers)"
	b16AureliaDamageLabel = "Aurelia, the Law Above — 3 damage to each opponent and you gain 3 life (five or more attackers)"
)

// Aurelia, the Law Above — Legendary Creature — Angel {3}{R}{W}, 4/4
// (EDHREC rank 1777):
//
//	"Flying, vigilance, haste
//	 Whenever a player attacks with three or more creatures, you draw
//	 a card.
//	 Whenever a player attacks with five or more creatures, Aurelia
//	 deals 3 damage to each of your opponents and you gain 3 life."
//
// The go-wide payoff that rewards everyone's alpha strikes. Three
// keywords on PrintedKeywords; two attack triggers on
// WheneverAPlayerAttacksWithAtLeast, which counts the creatures of one
// attack declaration and fires each ability once for it: a six-creature
// attack draws one card, and an additional combat draws again. "A
// player" is any player, Aurelia's controller included, and the
// damage goes to Aurelia's controller's opponents whoever attacked,
// as printed.
//
// Both rows declare when they fire (Fires player_attacks with
// AttackersAtLeast 3 and 5) and what one firing does, so a bot sees the
// attacker that sets them off (#6922).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "2a800427-ff8c-4b3c-baee-85211b70656d",
		Name:            "Aurelia, the Law Above",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "vigilance", "haste"},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.WheneverAPlayerAttacksWithAtLeast(3, aPlayerAttacked,
				b16AureliaDrawLabel, effects.Do(effects.DrawCards{N: 1})),
				game.Purpose{Fires: game.FiresPlayerAttacks, AttackersAtLeast: 3, Draws: 1}),
			effects.TriggerWithPurpose(effects.WheneverAPlayerAttacksWithAtLeast(5, aPlayerAttacked,
				b16AureliaDamageLabel, effects.Do(effects.DamageEachOpponent{N: 3}, effects.GainLife{Amount: 3})),
				game.Purpose{Fires: game.FiresPlayerAttacks, AttackersAtLeast: 5, DamageEachOpponent: 3, LifeGain: 3}),
		},
	})
}

// aPlayerAttacked is "a player attacks": a creature any player declared.
func aPlayerAttacked(ev game.Event, _ *game.Card, _ game.Characteristic, _ *game.Game) bool {
	return ev.Kind == game.EventAttack && ev.Actor != uuid.Nil
}
