package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Forcefield — Artifact {3} (Limited Edition Alpha, S82 second pass, #5642):
//
//	"{1}: The next time an unblocked creature of your choice would deal
//	 combat damage to you this turn, prevent all but 1 of that damage."
//
// The next-damage shield (CR 615.8) on the combat-only kind, protecting you.
// The creature is chosen as the ability resolves (CR 609.7a) among the
// unblocked attacking creatures (CR 509.1h); with none, no shield is made.
// "Unblocked creature" is rechecked as the damage would be dealt (CR
// 615.9). All but 1 of that instance's damage is prevented (Mod.AllBut); 1
// damage or less prevents nothing, so the shield is not used up (CR
// 609.7b).
//
// No simplification.
func init() {
	shield := effects.PreventNextDamageFromChosenSource(effects.ShieldYou, game.PermanentQuery{Types: []string{"creature"}})
	shield.CombatOnly = true
	shield.UnblockedCreature = true
	shield.AllBut = 1
	shield.Question = "Forcefield — choose an unblocked creature"
	effects.Register(effects.Spec{
		OracleID:     "bd6823fb-a696-4e6d-9c5e-3b55dfe03730",
		Name:         "Forcefield",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{effects.NextDamageShieldRow(
			"{1}: The next time an unblocked creature of your choice would deal combat damage to you this turn, prevent all but 1 of that damage.",
			effects.ManaCost("{1}"), nil, shield)},
	})
}
