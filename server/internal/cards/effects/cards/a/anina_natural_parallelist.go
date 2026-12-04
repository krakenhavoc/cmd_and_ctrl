package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Anina, Natural Parallelist — Legendary Creature — Human Wizard {1}{G}{U},
// 1/3 (Alchemy: Secrets of Strixhaven, S82 GAP7 f206, #6479):
//
//	"Whenever you cast a spell with {X} in its mana cost, conjure a random
//	 creature card with mana value X onto the battlefield.
//	 {T}: Add {G}{U}. Spend this mana only to cast spells with {X} in their
//	 mana costs."
//
// The cast trigger is Zaxara's ("{X} in its mana cost" is the spell's printed
// cost); X is the value announced for that spell, read as the trigger resolves
// from the spell or, gone, its last-known information (CR 608.2h). The
// creature comes from the C2 catalog (S7-17, game/random_catalog_card.go). The
// mana is Troyan, Gutsy Explorer's restriction without the mana-value branch.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "522453f5-15d0-43b3-9247-c846aee0eaa6",
		Name:         "Anina, Natural Parallelist",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, effects.SocB26YouCastASpellWithXInItsManaCost,
				"Anina, Natural Parallelist — conjure a random creature card with mana value X onto the battlefield",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					x, _ := ctx.Game.SpellXValueForEffect(ctx.Trigger().Event.CardID)
					_, err := effects.ConjureRandomCardFor(ctx, ctx.Controller(), game.ZoneBattlefield, false, effects.RandomCreatureWithManaValue(x))
					return err
				}))),
		},
		ManaAbilities: []effects.ManaAbility{{
			Cost:         effects.ManaAbilityCost{Tap: true},
			Produced:     "{G}{U}",
			Label:        "{T}: Add {G}{U}. Spend this mana only to cast spells with {X} in their mana costs.",
			Restrictions: []string{game.ManaRestrictSpellXCost},
		}},
	})
}
