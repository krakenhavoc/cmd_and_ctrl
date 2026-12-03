package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// March Toward Perfection — Sorcery {B} (Alchemy: Phyrexia, Arena; S82
// gap7 batch f211, #6479):
//
//	"You get a one-time boon with "When you cast a Phyrexian creature
//	 spell, that creature enters with an additional +1/+1 counter and
//	 deathtouch counter on it."
//	 Draft a card from March Toward Perfection's spellbook."
//
// The boon is EmblemSpec{Boon: true} (ADR 0099 amendment 2026-11-24), as
// Tenacious Pup's: its one trigger triggers once and the boon is gone; on
// resolution it marks the Phyrexian creature spell it watched with the two
// counters, so they ride that creature's entry (a spell that never
// resolves gets nothing, and the boon is spent all the same). The draft is
// the S7-18 seam (spellbooks.go).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f1761d24-a19e-43ea-bbb3-a987b5a2941b",
		Name:         "March Toward Perfection",
		Completeness: effects.CompletenessFull,
		OnResolve: effects.ResolveSteps(
			effects.CreateEmblem{},
			effects.DraftFromSpellbook{Book: effects.CheckSpellbook("March Toward Perfection")},
		),
		Emblem: &effects.EmblemSpec{
			Label:     "March Toward Perfection boon",
			Text:      "When you cast a Phyrexian creature spell, that creature enters with an additional +1/+1 counter and deathtouch counter on it.",
			Boon:      true,
			Triggered: []game.TriggeredAbility{marchTowardPerfectionBoonTrigger()},
		},
	})
}

// marchTowardPerfectionBoonTrigger is the boon's ability: on resolution it
// marks the Phyrexian creature spell it watched with the two counters.
func marchTowardPerfectionBoonTrigger() game.TriggeredAbility {
	const label = "March Toward Perfection boon — that creature enters with an additional +1/+1 counter and deathtouch counter"
	t := effects.On(game.EventCast, effects.YouCast(effects.And(effects.Creature(), effects.HasSubtype("Phyrexian"))), label, func(g *game.Game, item *game.StackItem) error {
		for _, kind := range []string{game.CounterPlusOne, game.CounterDeathtouch} {
			g.MarkSpellEntersWithCountersForEffect(item.Params.Object, game.PromisedCounter{
				Kind:       kind,
				Count:      1,
				Source:     item.SourceCardID,
				SourceName: "March Toward Perfection",
			})
		}
		return nil
	})
	t.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		item.Params.Object = game.ObjectRef{ID: ev.CardID, Epoch: g.ObjectEpochForEffect(ev.CardID)}
		return item
	}
	return t
}
