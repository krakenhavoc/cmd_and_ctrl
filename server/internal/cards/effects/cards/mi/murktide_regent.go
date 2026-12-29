package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Murktide Regent — Creature — Dragon 3/3 {5}{U}{U}:
//
//	"Delve
//	 Flying
//	 This creature enters with a +1/+1 counter on it for each instant
//	 and sorcery card exiled with it.
//	 Whenever an instant or sorcery card leaves your graveyard, put a
//	 +1/+1 counter on this creature."
//
// ADR 0100 sub-PR 2's first card. "Exiled with it" is CR 607.2q's link
// between the delve ability printed on the spell and the permanent it
// becomes: only the cards exiled to pay for THIS spell, and only while
// they are still in exile as those objects (CR 400.7). The entry clause
// is CountersPerDelved over game.CastCounts.Delved, so the counters are
// part of the entry (CR 614.1c): Doubling Season and Hardened Scales
// see them, and so does anything that watches counters being put on a
// permanent.
//
// The second ability is one trigger per card, not per batch: a Treasure
// Cruise that delves five instants puts five counters on it. Its own
// delve does not trigger it, because it is a spell on the stack while
// those cards leave (ADR 0100 §1). A card cast from the graveyard
// (flashback, escape) leaves it too, and its cast is the event
// (cardLeftYourGraveyard). "Your graveyard" is the graveyard you own.
//
// A CR 707.10 copy of the spell pays nothing, so the token it becomes
// enters with no counters from this clause (PaidCost.Delved is not
// copied, ADR 0100 sub-PR 1).
//
// No simplification.

const MurktideRegentOracle = "7f993ac7-c2cd-413c-a106-2c051a77ebf6"

func init() {
	effects.Register(effects.Spec{
		OracleID:        MurktideRegentOracle,
		Name:            "Murktide Regent",
		Completeness:    effects.CompletenessFull,
		Delve:           true,
		PrintedKeywords: []string{"flying"},
		EntersWithCountersFromCast: []game.EntryCountersFromCast{
			effects.CountersPerDelved(game.CounterPlusOne, effects.B08IsInstantOrSorceryCard),
		},
		Triggered: []game.TriggeredAbility{
			effects.GraveyardMovesOnly(effects.OnAny([]game.EventKind{game.EventZoneMove, game.EventCast},
				murktideInstantOrSorceryLeftYourGraveyard,
				"Murktide Regent — put a +1/+1 counter on this creature",
				effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1}))),
		},
	})
}

// murktideInstantOrSorceryLeftYourGraveyard is "whenever an instant or
// sorcery card leaves your graveyard".
func murktideInstantOrSorceryLeftYourGraveyard(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	c, ok := effects.CardThatLeftYourGraveyard(ev, source, g)
	return ok && WasInstantOrSorceryCardInAGraveyard(c)
}

// wasInstantOrSorceryCardInAGraveyard is the type question asked of the
// card as it was in the graveyard (wasCardInAGraveyard): an adventurer
// creature card cast as its Adventure is not an instant card.
func WasInstantOrSorceryCardInAGraveyard(c game.Card) bool {
	return effects.WasCardInAGraveyard(c, effects.B08IsInstantOrSorceryCard)
}
