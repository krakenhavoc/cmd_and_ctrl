package cardslu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Masterpiece Vault — Artifact {3} (Alchemy Horizons: Baldur's Gate, Arena;
// S82 gap7 batch f207, #6479):
//
//	"When this artifact is put into a graveyard from the battlefield, draft a
//	 card from Masterpiece Vault's spellbook and put it onto the
//	 battlefield. When an Equipment enters this way, attach it to up to one
//	 target creature you control.
//	 {5}: Sacrifice this artifact."
//
// The dies trigger drafts through the S7-18 seam (spellbooks.go), the pick
// conjured straight onto the battlefield. When it is an Equipment, the
// second sentence is a reflexive trigger (queued above the first, its target
// chosen as it goes on the stack, CR 603.3d) carrying the Equipment; it
// attaches it to the creature if there is one and both are still where they
// were (CR 301.5c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4d057a7d-1c66-4e39-acd5-91d68ef1ceae",
		Name:         "Masterpiece Vault",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisDies("Masterpiece Vault — draft a card from Masterpiece Vault's spellbook and put it onto the battlefield",
				effects.Do(effects.DraftFromSpellbook{
					Book: effects.CheckSpellbook("Masterpiece Vault"), Zone: game.ZoneBattlefield,
					ThenTail: masterpieceVaultEntered, Asked: true,
				})),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{5}: Sacrifice this artifact.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.ManaCost("{5}"),
			Effect:  effects.Do(effects.Instruction(effects.SacrificeThisIfStillHere)),
		}},
	})
}

// masterpieceVaultEntered is "When an Equipment enters this way": the
// reflexive attach, once the drafted card has landed. An on-disk key: never
// renamed, never reused.
var masterpieceVaultEntered = effects.CardTail("spellbook/masterpiece-vault-entered", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		c, ok := ctx.Game.LookupCardForEffect(id)
		if !ok || !c.HasSubtype("Equipment") {
			continue
		}
		return effects.ReflexiveTrigger{
			Label: "Masterpiece Vault — attach " + c.Name + " to up to one target creature you control",
			Cards: []uuid.UUID{id},
			Body:  masterpieceVaultAttachBody,
		}.Apply(ctx)
	}
	return nil
})

// masterpieceVaultAttachBody attaches the Equipment to the chosen creature.
var masterpieceVaultAttachBody = game.ReflexiveBody("masterpiece-vault/attach", effects.SimpleBody(func(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	equipment := ctx.PayloadCards()
	t, ok := effects.FirstLegalTarget(ctx)
	if len(equipment) == 0 || !ok {
		return nil
	}
	return g.AttachForEffect(equipment[0], t)
}), effects.ConstTargets(func() *game.TargetSpec {
	return effects.TargetCreature("up to one target creature you control", effects.YouControl()).WithCount(0, 1)
}))
