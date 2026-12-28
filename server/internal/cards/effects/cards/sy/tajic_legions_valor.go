package cardssy

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tajic, Legion's Valor — Legendary Creature — Human Soldier {2}{R}{W},
// 1/1 (Alchemy: Murders at Karlov Manor, Arena; S82 gap7 batch f211,
// #6479):
//
//	"Indestructible, haste
//	 At the beginning of combat on your turn, put a +1/+1 counter on Tajic,
//	 Legion's Valor. Then conjure a card with mana value equal to the
//	 number of +1/+1 counters on it from Tajic, Legion's Valor's spellbook
//	 onto the battlefield. It gains haste until end of turn and attacks
//	 this combat if able."
//
// The count is read after the counter lands, from Tajic as it is now or,
// once it has left, as it last existed on the battlefield (CR 608.2h). The
// card is the one of the checked-in spellbook (the S7-18 seam,
// spellbooks.go) with that mana value, read from its printed record (the
// list has one card at each of mana values 1 to 5); with none, at six or
// more counters, nothing is conjured. The conjured permanent gains haste until end
// of turn; its attack requirement ends with this combat (CR 511.3), as Legion
// Warboss's token's does.
//
// No simplification.
func init() {
	book := effects.CheckSpellbook("Tajic, Legion's Valor")
	effects.Register(effects.Spec{
		OracleID:        "da9c8b15-cfa1-443f-857e-06ce50c7b3b1",
		Name:            "Tajic, Legion's Valor",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"indestructible", "haste"},
		Triggered: []game.TriggeredAbility{
			effects.AtBeginningOfYourCombat("Tajic, Legion's Valor — put a +1/+1 counter on it, then conjure the spellbook card with that many mana value onto the battlefield",
				effects.Do(
					effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1},
					effects.Instruction(func(ctx *effects.Context) error {
						info, ok := ctx.SourcePermanent()
						if !ok {
							return nil
						}
						names := effects.SpellbookCardsWithManaValue(book, info.Counters[game.CounterPlusOne])
						if len(names) == 0 {
							return nil
						}
						return effects.Conjure{Names: names, AtRandom: true, Zone: game.ZoneBattlefield, ThenTail: tajicLegionsValorHaste}.Apply(ctx)
					}),
				)),
		},
	})
}

// tajicLegionsValorHaste is "It gains haste until end of turn and attacks
// this combat if able." An on-disk key: never renamed, never reused.
var tajicLegionsValorHaste = effects.CardTail("spellbook/tajic-legions-valor-haste", func(ctx *effects.Context, o game.TailOutcome) error {
	combat, inCombat := effects.DurationUntilEndOfCombat(ctx)
	for _, id := range o.IDs {
		if err := (effects.ScopedEffectFor{
			Target:   id,
			Mods:     []game.Mod{game.AddKeywordsMod("haste")},
			Duration: effects.DurationUntilEndOfTurn(ctx),
			Label:    "Tajic, Legion's Valor — it gains haste",
		}).Apply(ctx); err != nil {
			return err
		}
		if !inCombat {
			continue
		}
		if err := (effects.ScopedEffectFor{
			Target:   id,
			Mods:     []game.Mod{game.AddAttackRequirementMod(uuid.Nil)},
			Duration: combat,
			Label:    "Tajic, Legion's Valor — it attacks this combat if able",
		}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
})
