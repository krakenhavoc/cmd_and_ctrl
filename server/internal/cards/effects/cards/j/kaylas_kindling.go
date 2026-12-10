package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Kayla's Kindling — Enchantment {3}{R}{R} (Alchemy: Brothers' War,
// Arena; S82 gap7 batch f207, #6479):
//
//	"When Kayla's Kindling enters, it deals 2 damage to any target.
//	 At the beginning of your upkeep, draft a card from Kayla's Kindling's
//	 spellbook and exile it. Until end of turn, you may cast that card."
//
// The enter trigger is two damage to any target. The upkeep trigger drafts
// through the S7-18 seam (spellbooks.go) into the hand, exiles the drafted
// card, and grants a cast-only permission on that exiled object until end of
// turn (the normal cost is paid, at the card's normal timing).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "86795a55-0a22-435b-9d40-a468fddc1768",
		Name:         "Kayla's Kindling",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.Targeting(effects.WhenThisEnters("Kayla's Kindling — 2 damage to any target",
				effects.SourceDealsDamageToEachLegalTarget(2)), effects.TargetAny()), effects.ForTargets(effects.DamageToTarget(0, 2))),
			effects.AtYourUpkeep("Kayla's Kindling — draft a card from Kayla's Kindling's spellbook and exile it; until end of turn, you may cast that card",
				effects.Do(effects.DraftFromSpellbook{Book: effects.CheckSpellbook("Kayla's Kindling"), ThenTail: kaylasKindlingExile})),
		},
	})
}

// kaylasKindlingExile exiles the drafted card. An on-disk key: never
// renamed, never reused.
var kaylasKindlingExile = effects.CardTail("spellbook/kaylas-kindling-exile", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	return ctx.Game.ExileCardKeyedForEffect(o.IDs[0], ctx.Tail(kaylasKindlingMayCast))
})

// kaylasKindlingMayCast is "Until end of turn, you may cast that card", on
// the object that reached exile. An on-disk key: never renamed, never
// reused.
var kaylasKindlingMayCast = effects.CardTail("spellbook/kaylas-kindling-may-cast", func(ctx *effects.Context, o game.TailOutcome) error {
	effects.GrantPlayDraftedFromExile(ctx, o.IDs, ctx.Game.UntilEndOfTurnDuration(), true,
		"Kayla's Kindling", "Kayla's Kindling — you may cast that card this turn")
	return nil
})
