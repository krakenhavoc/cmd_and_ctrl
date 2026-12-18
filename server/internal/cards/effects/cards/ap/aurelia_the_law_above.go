package cardsap

import (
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
// b16PlayerAttackedWithAtLeast, which counts the attacking creatures
// the declaring player controls after each declaration and fires
// each ability once per declaration — the engine emits EventAttack
// per creature, so the count reaching the threshold is what
// triggers, and the dedup — every later event of the same batch
// (OncePerBatch, see docs/adding-cards.md), then the rest of the turn — is
// what keeps a six-creature attack from drawing four cards. "A
// player" is any player, Aurelia's controller included, and the
// damage goes to Aurelia's controller's opponents whoever attacked,
// as printed.
//
// Both rows declare when they fire (Fires player_attacks with
// AttackersAtLeast 3 and 5) and what one firing does, so a bot sees the
// attacker that sets them off (#6922).
//
// Declared weaker than printed: with an extra combat in the same
// turn the abilities would not fire again. The engine has no extra
// combats, so nothing reaches it today.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "2a800427-ff8c-4b3c-baee-85211b70656d",
		Name:            "Aurelia, the Law Above",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "vigilance", "haste"},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.OncePerBatch(effects.On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B16PlayerAttackedWithAtLeast(ev, source, g, 3, b16AureliaDrawLabel)
			}, b16AureliaDrawLabel, effects.Do(effects.DrawCards{N: 1}))),
				game.Purpose{Fires: game.FiresPlayerAttacks, AttackersAtLeast: 3, Draws: 1}),
			effects.TriggerWithPurpose(effects.OncePerBatch(effects.On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B16PlayerAttackedWithAtLeast(ev, source, g, 5, b16AureliaDamageLabel)
			}, b16AureliaDamageLabel, effects.Do(effects.DamageEachOpponent{N: 3}, effects.GainLife{Amount: 3}))),
				game.Purpose{Fires: game.FiresPlayerAttacks, AttackersAtLeast: 5, DamageEachOpponent: 3, LifeGain: 3}),
		},
	})
}
