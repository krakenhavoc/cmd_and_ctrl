package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Arms Scavenger — Creature — Human Warrior {1}{R}, 2/2 (Alchemy: Innistrad:
// Midnight Hunt, Arena; S82 gap7 batch f209, #6479):
//
//	"At the beginning of your upkeep, draft a card from this creature's
//	 spellbook, then exile it. Until end of turn, you may play that card.
//	 Equip abilities you activate cost {1} less to activate."
//
// The draft is the S7-18 seam (spellbooks.go), into the hand; its keyed tail
// exiles the drafted card and grants a play permission over that exiled object
// until end of turn (a land is played with the turn's land drop, a spell is
// cast for its normal cost at its normal timing). The discount is Eowyn's
// equip reduction.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9a884415-caa2-40bc-b935-b00e5ab6779e",
		Name:         "Arms Scavenger",
		Completeness: effects.CompletenessFull,
		CostModifiers: []game.CostModifier{
			effects.EquipAbilitiesYouActivateCostLess(1, "Equip abilities you activate cost {1} less to activate."),
		},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Arms Scavenger — draft a card from this creature's spellbook, then exile it; until end of turn you may play that card",
				effects.Do(effects.DraftFromSpellbook{Book: effects.CheckSpellbook("Arms Scavenger"), ThenTail: armsScavengerExile})),
		},
	})
}

// armsScavengerExile exiles the drafted card. An on-disk key: never renamed,
// never reused.
var armsScavengerExile = effects.CardTail("spellbook/arms-scavenger-exile", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	return ctx.Game.ExileCardKeyedForEffect(o.IDs[0], ctx.Tail(armsScavengerMayPlay))
})

// armsScavengerMayPlay is "Until end of turn, you may play that card", on the
// object that reached exile. An on-disk key: never renamed, never reused.
var armsScavengerMayPlay = effects.CardTail("spellbook/arms-scavenger-may-play", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		c, ok := ctx.Game.LookupCardForEffect(id)
		if !ok {
			continue
		}
		ctx.Game.GrantCastPermissionToCardsForEffect(game.CastPermission{
			Player:     ctx.Controller(),
			Zone:       game.ZoneExile,
			Duration:   ctx.Game.UntilEndOfTurnDuration(),
			Source:     ctx.Source(),
			SourceName: "Arms Scavenger",
			Label:      "Arms Scavenger — you may play " + c.Name + " this turn",
		}, []game.Card{c})
	}
	return nil
})
