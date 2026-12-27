package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Draconic Debut — Sorcery {X}{R} (Alchemy: Wilds of Eldraine, S82 GAP7
// f101, #6479):
//
//	"Draconic Debut deals X damage to any target.
//	 The next Dragon creature spell you cast costs {X} less to cast."
//
// X is read as the spell resolves, and the second sentence is a next-spell
// promise over Dragon creature spells that carries that number as a generic
// reduction. It has no expiry (it is not "this turn"): it lasts until a
// Dragon creature spell uses it. The damage is dealt even when the target is
// gone; the promise is made either way (CR 608.2b: the spell resolves as long
// as it has one legal target, and with none it is countered on resolution).
//
// No simplification.
func init() {
	const name = "Draconic Debut"
	effects.Register(effects.Spec{
		OracleID:     "9c84a583-ee2c-46dc-95fd-6b192252d289",
		Name:         name,
		XMatters:     true,
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetAny(),
		Purpose:      effects.ForTargets(game.TargetPurpose{Slot: 0, DamageIsX: true}),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(item.Targets) > 0 {
				if err := (effects.DealDamage{Source: ctx.Source(), Target: item.Targets[0].ID, Amount: ctx.X()}).Apply(ctx); err != nil {
					return err
				}
			}
			return effects.GrantNextSpellPromise{From: name, NoExpiry: true, Promise: game.NextSpellPromise{
				Filter: game.PermissionFilter{CreatureOnly: true, CreatureType: ctx.TextSubtype("Dragon")},
				Reduce: ctx.X(),
				Text:   "The next Dragon creature spell you cast costs {X} less to cast.",
			}}.Apply(ctx)
		},
	})
}
