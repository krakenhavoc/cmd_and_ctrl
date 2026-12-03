package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f110_helpers.go — shared pieces for GAP7 batch f110, the
// Alchemy seek cards of Kamigawa, Phyrexia and Tarkir (S82, #6479, seam
// S7-03).

// S82F110NonlandMVAtMost is the seek quality "a nonland card with mana
// value N or less".
func S82F110NonlandMVAtMost(n int) func(c game.Card) bool {
	return func(c game.Card) bool { return !c.IsLand() && c.ManaValue() <= n }
}

// s82F110ArtilleryDiscarded is Artillery Enthusiast's "if you do": seek a
// card with mana value equal to the discarded card's. An on-disk key: never
// renamed, never reused.
var s82F110ArtilleryDiscarded = game.RegisterDiscardThen("choose-cards/s82-gap7-f110-artillery-enthusiast-seek", func(g *game.Game, r game.DiscardsDone) error {
	ids := r.Discarded.Cards()
	if len(ids) == 0 {
		return nil
	}
	c, ok := g.LookupCardForEffect(ids[0])
	if !ok {
		return nil
	}
	ctx, _ := AskedContext(g, r.Item, r.Player, r.Source, nil)
	return Seek{N: 1, Match: S82F110ManaValueIs(c.ManaValue())}.Apply(ctx)
})

// S82F110ManaValueIs is the seek quality "a card with mana value n".
func S82F110ManaValueIs(n int) func(c game.Card) bool {
	return func(c game.Card) bool { return c.ManaValue() == n }
}

// S82F110ArtilleryEnthusiastEnters is "When this creature enters, you may
// discard a card. If you do, seek a card with mana value equal to that
// card's mana value."
func S82F110ArtilleryEnthusiastEnters(label string) game.TriggeredAbility {
	return WhenThisEnters(label, func(g *game.Game, item *game.StackItem) error {
		return g.PlayerDiscardsThenKeyedForEffect(game.DiscardPrompt{
			Player:   item.Controller,
			Source:   item.SourceCardID,
			N:        1,
			UpTo:     true,
			Question: label,
			Asked:    game.NewAskedItem(item),
		}, s82F110ArtilleryDiscarded, nil)
	})
}

// S82F110Poison is how many poison counters player has.
func S82F110Poison(g *game.Game, player uuid.UUID) int {
	if p := g.PlayerByIDForEffect(player); p != nil {
		return p.Poison
	}
	return 0
}

// S82F110GlisteningExtractorUpkeep is "At the beginning of your upkeep, if
// there are one or more oil counters on this artifact, seek a card with mana
// value equal to the number of oil counters on it, then remove an oil
// counter from it." The intervening if (CR 603.4) is read as it triggers and
// as it resolves.
func S82F110GlisteningExtractorUpkeep(label string) game.TriggeredAbility {
	return On(game.EventStepBegan, AllOf(StepBegan(game.StepUpkeep, true), func(_ game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
		return source != nil && source.Counters[S82OneB12Oil] > 0
	}), label, func(g *game.Game, item *game.StackItem) error {
		c, ok := g.LookupCardForEffect(item.SourceCardID)
		if !ok || !OnBattlefield(g, item.SourceCardID) || SourceIsNewObject(g, item) {
			return nil
		}
		oil := c.Counters[S82OneB12Oil]
		if oil < 1 {
			return nil
		}
		ctx := NewContext(g, item)
		if err := (Seek{N: 1, Match: S82F110ManaValueIs(oil)}).Apply(ctx); err != nil {
			return err
		}
		return AddCounter{Target: item.SourceCardID, Kind: S82OneB12Oil, N: -1}.Apply(ctx)
	})
}

// S82F110PhyrexianHarvesterDamaged is "Whenever this creature is dealt
// damage, seek that many nonland cards. At the beginning of your next end
// step, discard those cards." The sought cards go to the hand together, and
// the delayed trigger remembers each with its CR 400.7 epoch, so a card that
// left the hand meanwhile is a new object and is not discarded.
func S82F110PhyrexianHarvesterDamaged(label string) game.TriggeredAbility {
	return Cmdr2B08EnrageTrigger(label, func(g *game.Game, item *game.StackItem) error {
		if item.Trigger == nil {
			return nil
		}
		ctx := NewContext(g, item)
		ids := SeekPick(ctx, ctx.Controller(), func(c game.Card) bool { return !c.IsLand() }, item.Trigger.Event.Amount)
		if len(ids) == 0 {
			return nil
		}
		return g.TakeFromLibraryToHandKeyedForEffect(ctx.Controller(), ids, game.KeyedTail{
			Ref: s82F110HarvesterSought, Player: ctx.Controller(), Source: item.SourceCardID,
		})
	})
}

var s82F110HarvesterSought = game.RegisterTail("s82-gap7-f110/phyrexian-harvester-sought", func(g *game.Game, o game.TailOutcome) error {
	var objs []game.ObjectRef
	for _, id := range o.IDs {
		if c, ok := g.LookupCardForEffect(id); ok {
			objs = append(objs, game.ObjectRef{ID: id, Epoch: c.ObjectEpoch})
		}
	}
	if len(objs) == 0 {
		return nil
	}
	g.ScheduleDelayedTriggerForEffect(game.DelayedTrigger{
		Controller:         o.Tail.Player,
		SourceCardID:       o.Tail.Source,
		Label:              "Phyrexian Harvester — discard the sought cards",
		At:                 game.StepEnd,
		ControllerTurnOnly: true,
		Body:               s82F110HarvesterDiscardBody,
		Params:             game.EffectParams{Objects: objs},
	})
	return nil
})

var s82F110HarvesterDiscardBody = game.DelayedBody("s82-gap7-f110/phyrexian-harvester-discard", func(g *game.Game, item *game.StackItem, p game.EffectParams) error {
	var ids []uuid.UUID
	for _, o := range p.Objects {
		c, ok := g.LookupCardForEffect(o.ID)
		if !ok || c.ObjectEpoch != o.Epoch {
			continue
		}
		if z := g.FindCardZoneForEffect(o.ID); z != nil && z.Kind == game.ZoneHand {
			ids = append(ids, o.ID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	return g.DiscardCardsKeyedForEffect(item.Controller, ids, item.SourceCardID, game.KeyedTail{})
})

// S82F110SpawningPodSeek is Spawning Pod's resolution: "Seek a creature card
// with mana value equal to 1 plus the sacrificed creature's mana value and
// put that card onto the battlefield. That creature is a Phyrexian in
// addition to its other types." The sacrificed creature's mana value is its
// last-known value (CR 608.2h); the card enters straight from the library,
// and the type is added to the permanent that entered, for as long as it
// stays that object.
func S82F110SpawningPodSeek(ctx *Context) error {
	mv := SacrificedManaValue(ctx) + 1
	ids := SeekPick(ctx, ctx.Controller(), func(c game.Card) bool {
		return c.IsCreature() && c.ManaValue() == mv
	}, 1)
	if len(ids) == 0 {
		return nil
	}
	entries := []game.BatchEntry{{CardID: ids[0], From: game.ZoneLibrary}}
	return ctx.Game.PutOntoBattlefieldTogetherKeyedForEffect(entries,
		game.ZoneEntryOptions{Controller: ctx.Controller()}, ctx.ItemTail(s82F110PodPhyrexian))
}

var s82F110PodPhyrexian = CardTail("then/s82-gap7-f110-spawning-pod-phyrexian", func(ctx *Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		if err := (ScopedEffectFor{
			Target:   id,
			Mods:     []game.Mod{game.AddSubtypesMod(ctx.TextSubtypes("Phyrexian")...)},
			Duration: game.IndefiniteDuration(),
			Label:    "Spawning Pod — it is a Phyrexian in addition to its other types",
		}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
})
