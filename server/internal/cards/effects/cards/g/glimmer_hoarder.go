package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Glimmer Hoarder — Creature — Human Survivor {1}{B}, 2/2 (Alchemy: Duskmourn,
// Arena; S82 gap7 batch f208, #6479):
//
//	"Survival — At the beginning of your second main phase, if Glimmer Hoarder
//	 is tapped, you lose 1 life and draft a card from Glimmer Hoarder's
//	 spellbook. That card perpetually becomes an enchantment in addition to its
//	 other types."
//
// Survival is the catalog's trigger (survival.go, an intervening "if", CR
// 603.4). The life loss and the draft are in order (the S7-18 seam,
// spellbooks.go); the drafted card then gets the S7-04 perpetual type change
// (game.AddTypesMod), wherever it is, so it is an enchantment creature card in
// the hand and a permanent after it is cast.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a7536283-e209-4add-a640-e52b072b2cd7",
		Name:         "Glimmer Hoarder",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Survival("Glimmer Hoarder — Survival: you lose 1 life and draft a card from Glimmer Hoarder's spellbook; that card perpetually becomes an enchantment in addition to its other types",
				effects.Do(effects.YouLoseLife(1), effects.DraftFromSpellbook{
					Book: effects.CheckSpellbook("Glimmer Hoarder"), ThenTail: glimmerHoarderEnchantment,
				})),
		},
	})
}

// glimmerHoarderEnchantment is "That card perpetually becomes an enchantment
// in addition to its other types". An on-disk key: never renamed, never reused.
var glimmerHoarderEnchantment = effects.CardTail("spellbook/glimmer-hoarder-enchantment", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		if err := effects.PerpetuallyModifyCard(ctx, id, game.AddTypesMod("Enchantment")); err != nil {
			return err
		}
	}
	return nil
})
