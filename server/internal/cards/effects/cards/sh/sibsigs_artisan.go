package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sibsig's Artisan — Creature — Human Artificer {1}{B}, 3/2 (Alchemy: Tarkir:
// Dragonstorm, S82 GAP8 g008, #6479):
//
//	"Renew — {1}{B}{B}, Exile this card from your graveyard: Put three +1/+1
//	 counters on target creature you control. It perpetually gains this
//	 ability. Activate only as a sorcery."
//
// "This ability" is the renew ability itself, which works from a graveyard: a
// graveyard bundle this card registers (ADR 0093) holding the same ability,
// granted perpetually (S7-04) to the creature, which a card in the graveyard
// offers (game.abilityGrantsOf). So the creature, once it dies, can renew in
// turn, and gives the ability on again.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8fd27f65-fe92-481e-be22-39e67c01ec9b",
		Name:         "Sibsig's Artisan",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.Gap8SibsigRenew()},
		Grants: []effects.AbilityGrant{{
			Key:       effects.Gap8SibsigRenewKey,
			Zone:      game.ZoneGraveyard,
			Activated: []effects.ActivatedAbility{effects.Gap8SibsigRenew()},
			Text:      "Renew — {1}{B}{B}, Exile this card from your graveyard: Put three +1/+1 counters on target creature you control. It perpetually gains this ability. Activate only as a sorcery.",
		}},
	})
}
