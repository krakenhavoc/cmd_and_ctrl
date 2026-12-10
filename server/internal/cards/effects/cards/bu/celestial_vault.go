package cardsbu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Celestial Vault — Artifact {1}{W} (Alchemy: Streets of New Capenna, Arena; S82
// gap7 batch f212, #6479):
//
//	"{W}, {T}: Draft a card from Celestial Vault's spellbook and exile it face
//	 down.
//	 {1}, Sacrifice this artifact: Put all cards exiled with this artifact into
//	 their owners' hands."
//
// The draft is the S7-18 seam (spellbooks.go); its keyed tail exiles the drafted
// card face down (CR 406.3a: nobody may look at it) and linked to the Vault as
// the object it is (CR 607.2a). The second ability reads the link off the
// object the ability came from, which the sacrifice cost does not change, and
// moves every linked card to its owner's hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2ec81b8c-5b9b-4fa6-8bcb-122624b444a3",
		Name:         "Celestial Vault",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{W}, {T}: Draft a card from Celestial Vault's spellbook and exile it face down.",
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Cost:    effects.Plus(effects.ManaCost("{W}"), effects.TapCost()),
				Effect:  effects.Do(effects.DraftFromSpellbook{Book: effects.CheckSpellbook("Celestial Vault"), ThenTail: celestialVaultExile}),
			},
			{
				Label:   "{1}, Sacrifice this artifact: Put all cards exiled with this artifact into their owners' hands.",
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Cost:    effects.Plus(effects.ManaCost("{1}"), effects.SacrificeThis()),
				Effect: effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					ref, ok := ctx.SourceRef()
					if !ok {
						return nil
					}
					var ids []uuid.UUID
					for _, c := range ctx.Game.ExiledWithForEffect(game.PermissionCardRef(ref)) {
						ids = append(ids, c.InstanceID)
					}
					if len(ids) == 0 {
						return nil
					}
					ctx.Game.BounceCardsToHandForEffect(ids)
					return nil
				})),
			},
		},
	})
}

// celestialVaultExile exiles the drafted card face down, linked to the Vault.
// An on-disk key: never renamed, never reused.
var celestialVaultExile = effects.CardTail("spellbook/celestial-vault-exile", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		if _, err := ctx.Game.ExileFaceDownLinkedForEffect(ctx.Source(), ctx.Controller(), id); err != nil {
			return err
		}
	}
	return nil
})
