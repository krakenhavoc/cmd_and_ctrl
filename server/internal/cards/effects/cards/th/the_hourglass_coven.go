package cardsth

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Hourglass Coven — Legendary Creature — Hag Warlock {4}{B}{B}, 3/3
// (Alchemy Horizons: Baldur's Gate, Arena; S82 gap7 batch f207, #6479):
//
//	"When The Hourglass Coven enters the battlefield, draft a card from The
//	 Hourglass Coven's spellbook twice, then put those cards onto the
//	 battlefield.
//	 Other Warlocks you control get +1/+1."
//
// Two drafts in turn (the S7-18 seam, spellbooks.go), each into the hand; the
// second carries the first card on its keyed tail, and once both have landed
// the cards still in their owner's hand are put onto the battlefield
// together (one batch, so each enters seeing the other, CR 603.6a). The
// anthem is the catalog's tribal lord over Warlocks (CR 613.4c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f40def64-c010-4267-a1ab-de60323d912d",
		Name:         "The Hourglass Coven",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.TribalAnthem(effects.TribeFilter{Tribes: []string{"Warlock"}, Others: true, YoursOnly: true}, 1, 1),
		},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("The Hourglass Coven — draft a card from The Hourglass Coven's spellbook twice, then put those cards onto the battlefield",
				effects.Do(effects.DraftFromSpellbook{
					Book: effects.CheckSpellbook("The Hourglass Coven"), ThenTail: hourglassCovenSecond,
				})),
		},
	})
}

// hourglassCovenSecond is the second draft, carrying the first card. An
// on-disk key: never renamed, never reused.
var hourglassCovenSecond = effects.CardTail("spellbook/the-hourglass-coven-second", func(ctx *effects.Context, o game.TailOutcome) error {
	return effects.DraftFromSpellbook{
		Book: "The Hourglass Coven", ThenTail: hourglassCovenPut, Carry: o.IDs,
	}.Apply(ctx)
})

// hourglassCovenPut puts both drafted cards onto the battlefield, those
// still in their owner's hand. An on-disk key: never renamed, never reused.
var hourglassCovenPut = effects.CardTail("spellbook/the-hourglass-coven-put", func(ctx *effects.Context, o game.TailOutcome) error {
	var ids []uuid.UUID
	for _, id := range append(slices.Clone(o.Tail.Carry), o.IDs...) {
		z := ctx.Game.FindCardZoneForEffect(id)
		if z == nil || z.Kind != game.ZoneHand || z.Owner != ctx.Controller() {
			continue
		}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return nil
	}
	return ctx.Game.PutCardsFromHandOntoBattlefieldKeyedForEffect(ids, game.HandEntryOptions{}, game.KeyedTail{})
})
