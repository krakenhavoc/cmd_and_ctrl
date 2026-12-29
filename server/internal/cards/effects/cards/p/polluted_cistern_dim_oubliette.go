package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Polluted Cistern // Dim Oubliette — Enchantment — Room (ADR 0103):
//
//	Polluted Cistern {1}{B}: "Whenever one or more cards are put into
//	 your graveyard from your library, each opponent loses 1 life for
//	 each card type among those cards."
//	Dim Oubliette {4}{B}: "When you unlock this door, mill three cards,
//	 then return a creature card from your graveyard to the battlefield."
//
// Polluted Cistern fires once per batch of library-to-graveyard moves
// (a three-card mill is one trigger) and reads the types of every card
// of that batch when it resolves. Dim Oubliette mills in the mill's
// continuation and then asks for a creature card from the whole
// graveyard, the milled cards included.
//
// The Cistern's count is frozen as its trigger is put on the stack, once
// the batch has happened (the types are printed, so it is the count the
// trigger would read as it resolves), and the loss is a described step:
// beside a draw or another trigger that leaves its owner's graveyard alone,
// the order can't matter and no one is asked (#10063).
func init() {
	const cistern = "Polluted Cistern — each opponent loses 1 life for each card type among those cards"
	effects.Register(effects.Room(effects.RoomSpec{
		OracleID:     "cfcf34ba-b412-447f-b200-d841371c0a1c",
		Name:         "Polluted Cistern // Dim Oubliette",
		Completeness: effects.CompletenessFull,
		Left: effects.Door{Triggered: []game.TriggeredAbility{
			pollutedCisternDrain(cistern),
		}},
		Right: effects.Door{Triggered: []game.TriggeredAbility{
			effects.WhenYouUnlockThisDoor(game.DoorRight, "Dim Oubliette — mill three cards, then return a creature card from your graveyard to the battlefield",
				effects.RoomsBMillThenReturnAChosenCreatureCard(3)),
		}},
	}))
}

// pollutedCisternDrain is Polluted Cistern's row: once per batch of cards
// put into your graveyard from your library, with the batch's card types
// counted into the item as it is built. The row waits for its batch to
// settle (ThatManyEvents, the "one or more" shape of Cryptcaller Chariot),
// so the Build sees every card the batch moved, not only the first.
func pollutedCisternDrain(label string) game.TriggeredAbility {
	t := effects.GraveyardMovesOnly(effects.OncePerBatch(effects.WithAtBatchEnd(effects.OnAny([]game.EventKind{game.EventMill, game.EventZoneMove},
		effects.RoomsBCardPutIntoYourGraveyardFromLibrary, label, effects.Do(effects.EachOpponentLosesCardTypesMilled{})), effects.ThatManyEvents())))
	t.Build = effects.RoomsBFreezeCardTypesMilled(label)
	return t
}
