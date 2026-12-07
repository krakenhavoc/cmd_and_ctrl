package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Highland Runner — Legendary Creature — Elk Gamer 6/6 {4}{W}{W}
// (Unknown Event playtest, S82 GAP8 batch g030, seam S8-15, #6479):
//
//	"When The Highland Runner enters and at the beginning of the first
//	 upkeep in a game where it's your commander, you may have each
//	 player's life total become 20. If you do, each of your commanders
//	 stop being commanders this game. Shuffle them into your library.
//	 (They no longer go to the command zone.)
//	 Ready to run (You can have two commanders if both have ready to
//	 run.)"
//
// One triggered ability with two trigger conditions: The Highland Runner
// entering the battlefield, and the beginning of the game's first upkeep
// (the first turn's, whoever's it is) while it is in the command zone as
// its owner's commander. "You may" is asked as it resolves (CR 603.5).
// On a yes each player's life total becomes 20 (CR 119.5: each gains or
// loses the difference); then every card that is your commander, in any
// zone, stops being one (StopBeingCommanderForEffect) and is shuffled
// into your library, so no CR 903.9 choice is offered for it. The
// Highland Runner itself is shuffled in too when it is one of them.
// "Ready to run" is a deck-building pairing the deck checker reads off
// the oracle text (deck/commander_variants.go).
//
// No simplification.
func init() {
	t := effects.OnAny([]game.EventKind{game.EventETB, game.EventBeginUpkeep}, highlandRunnerTriggers,
		"The Highland Runner — you may have each player's life total become 20; if you do, your commanders stop being commanders and are shuffled into your library",
		highlandRunnerResolve)
	t.Zones = []game.ZoneKind{game.ZoneBattlefield, game.ZoneCommand}
	t.OptionalPrompt = &game.TriggerOptionalPrompt{
		Question: "The Highland Runner — have each player's life total become 20? (Your commanders stop being commanders and are shuffled into your library.)",
	}
	effects.Register(effects.Spec{
		OracleID:     "718ee3f1-13d0-4079-9941-8a703dafbc6b",
		Name:         "The Highland Runner",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{t},
	})
}

// highlandRunnerTriggers is the two conditions: this permanent entered,
// or the first upkeep of the game began while this card is its owner's
// commander in the command zone.
func highlandRunnerTriggers(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
	switch ev.Kind {
	case game.EventETB:
		return effects.Self(ev, source, lki, g) && g.Battlefield.Contains(source.InstanceID)
	case game.EventBeginUpkeep:
		if g.Turn.Seq != 1 || !source.IsCommander || source.Owner != source.Controller {
			return false
		}
		z := g.FindCardZoneForEffect(source.InstanceID)
		return z != nil && z.Kind == game.ZoneCommand
	}
	return false
}

func highlandRunnerResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	for _, p := range g.Seats {
		if p == nil || p.Eliminated {
			continue
		}
		if err := effects.B31LifeBecomes(ctx, p.ID, 20); err != nil {
			return err
		}
	}
	you := item.Controller
	commanders := effects.OwnedCommanders(g, you)
	if len(commanders) == 0 {
		return nil
	}
	for _, id := range commanders {
		g.StopBeingCommanderForEffect(you, id)
	}
	var tuck []uuid.UUID
	for _, id := range commanders {
		if !highlandRunnerInLibrary(g, you, id) {
			tuck = append(tuck, id)
		}
	}
	if len(tuck) == 0 {
		return g.ShuffleLibraryForEffect(you)
	}
	// Keyed, so the shuffle runs once the cards have landed, whatever a
	// replacement on the way asked (#911).
	return g.TuckCardsToLibraryKeyedForEffect(tuck, game.TuckOptions{}, ctx.ItemTail(highlandRunnerShuffle))
}

// highlandRunnerShuffle shuffles your library once your former
// commanders are in it. An on-disk key.
var highlandRunnerShuffle = effects.CardTail("tail/highland-runner-shuffle", func(ctx *effects.Context, _ game.TailOutcome) error {
	return ctx.Game.ShuffleLibraryForEffect(ctx.Controller())
})

func highlandRunnerInLibrary(g *game.Game, you, id uuid.UUID) bool {
	z := g.FindCardZoneForEffect(id)
	return z != nil && z.Kind == game.ZoneLibrary && z.Owner == you
}
