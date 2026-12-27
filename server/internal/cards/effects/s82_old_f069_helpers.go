package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f069_helpers.go — shared pieces for gap7 batch f069 (#6479).

// CageCounter is the kind of Seer of the Bright Side's counters.
const CageCounter = "cage"

// RestrictSelfWhileItHasCounter is "this creature can't <restriction> as
// long as it has a <kind> counter": a layer-6 self static that reads the
// counter on the permanent as the layers run (CR 613.1f).
func RestrictSelfWhileItHasCounter(kind string, r game.Restriction, label string) game.StaticAbility {
	return game.StaticAbility{
		Label: label,
		Layer: game.Layer6Ability,
		AppliesTo: func(target *game.Card, g *game.Game, source *game.Card) bool {
			return SelfOnly(target, g, source) && target.Counters[kind] > 0
		},
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			c.Restrictions |= r
		},
	}
}

var seerOfTheBrightSideDestroyBody = game.ReflexiveBody("seer-of-the-bright-side/destroy",
	SimpleBody(func(g *game.Game, item *game.StackItem) error {
		return DestroyTheTargetPermanent(item, NewContext(g, item))
	}),
	ConstTargets(func() *game.TargetSpec {
		return TargetCreature("target creature an opponent controls", OpponentControls())
	}))

// SeerOfTheBrightSideUpkeep is "At the beginning of your upkeep, remove a
// cage counter from this creature. When the last cage counter is removed
// this way, destroy target creature an opponent controls." The reflexive
// trigger (CR 603.12) is created only when this removal took the last one.
func SeerOfTheBrightSideUpkeep(g *game.Game, item *game.StackItem) error {
	c, ok := g.LookupCardForEffect(item.SourceCardID)
	if !ok || c.Counters[CageCounter] <= 0 {
		return nil
	}
	ctx := NewContext(g, item)
	if err := (AddCounter{Target: item.SourceCardID, Kind: CageCounter, N: -1}).Apply(ctx); err != nil {
		return err
	}
	if after, ok := g.LookupCardForEffect(item.SourceCardID); !ok || after.Counters[CageCounter] > 0 {
		return nil
	}
	return WhenYouDo("Seer of the Bright Side — destroy target creature an opponent controls",
		seerOfTheBrightSideDestroyBody).Apply(ctx)
}

// --- Shroomsday, Feast Spoiler's Food -------------------------------------

// ShroomsdayPoisonAmongPlayers is "the number of poison counters among
// players", read live on every layer pass. A player who has left the game
// isn't one of them.
func ShroomsdayPoisonAmongPlayers(g *game.Game, _ *game.Card) int {
	n := 0
	for _, p := range g.Seats {
		if p != nil && !p.Eliminated {
			n += p.Counters[game.CounterPoison]
		}
	}
	return n
}

// ShroomsdayFoodToken is the Food with vanishing 2 and "When the last time
// counter is removed from this Food, you lose 3 life and get two poison
// counters." It is made with two time counters (CR 702.63a).
func ShroomsdayFoodToken() game.Card { return TokenFromCatalog(PrintedShroomsdayFoodToken) }

// PrintedShroomsdayFoodToken is that Food as PRINTED. Its slug is an on-disk
// identity and is never renamed.
func PrintedShroomsdayFoodToken() TokenTemplate {
	food := printedFoodToken()
	last := On(game.EventCounterPlaced, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		return ev.Target == source.InstanceID && ev.Label == game.CounterTime &&
			ev.Amount == 0 && g.CounterCountBeforeForEffect(ev) > 0
	}, "Food — you lose 3 life and get two poison counters", func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		if err := YouLoseLife(3).Apply(ctx); err != nil {
			return err
		}
		return g.AddPlayerCounterByForEffect(item.SourceCardID, item.Controller, game.CounterPoison, 2)
	})
	food.Slug = "food-vanishing-poison"
	food.Triggered = append(Cmdr2B17VanishingTriggers(), last)
	food.Text = "Vanishing 2\n" + food.Text + "\nWhen the last time counter is removed from this Food, you lose 3 life and get two poison counters."
	return food
}

// ShroomsdayUpkeepFood is "At the beginning of each player's upkeep, they
// create a Food token with vanishing 2 …": the player whose upkeep it is
// makes and controls it.
func ShroomsdayUpkeepFood(g *game.Game, item *game.StackItem) error {
	return CreateTokenAdvanced{
		Controller: item.Trigger.Event.Actor,
		Spec:       Token(ShroomsdayFoodToken()).WithCounters(game.CounterTime, 2),
		N:          1,
	}.Apply(NewContext(g, item))
}
