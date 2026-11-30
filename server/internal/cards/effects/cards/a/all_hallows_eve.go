package cardsa

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// All Hallow's Eve — Sorcery {2}{B}{B} (Legends, S82 OLD batch 874, #5639):
//
//	"Exile All Hallow's Eve with two scream counters on it.
//	 At the beginning of your upkeep, if this card is exiled with a scream
//	 counter on it, remove a scream counter from it. If there are no more
//	 scream counters on it, put it into your graveyard and each player returns
//	 all creature cards from their graveyard to the battlefield."
//
// Inspiring Refrain's exile with counters (the spell exiles itself as it
// resolves, the tail putting the counters on the card that reached exile) and a
// trigger that watches from exile (TriggeredAbility.Zones, as suspend does). An
// intervening "if" (CR 603.4) on the scream counter, checked as the upkeep
// begins and as the ability resolves. The creature cards are read AFTER the card
// has gone to the graveyard (it is no creature) and enter together, each under
// its owner's control (CR 400.3), so each creature sees the others enter.
func init() {
	const kind = "scream"
	upkeep := effects.AtYourUpkeep("All Hallow's Eve — remove a scream counter; if none are left, put it into your graveyard and each player returns all creature cards from their graveyard to the battlefield",
		oldB874AllHallowsEveUpkeep)
	upkeep.Zones = []game.ZoneKind{game.ZoneExile}
	hasScream := func(g *game.Game, id uuid.UUID) bool {
		c, ok := g.LookupCardForEffect(id)
		return ok && c.Counters[kind] > 0
	}
	when := upkeep.AppliesTo
	upkeep.AppliesTo = func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
		return source != nil && hasScream(g, source.InstanceID) && (when == nil || when(ev, source, lki, g))
	}
	effects.Register(effects.Spec{
		OracleID:     "ebed900f-6de3-4ae7-9795-fae34882298d",
		Name:         "All Hallow's Eve",
		Completeness: effects.CompletenessFull,
		OnResolve: effects.ResolveSteps(effects.Instruction(func(ctx *effects.Context) error {
			return effects.ExileTarget{Target: ctx.Item.SourceCardID, ThenTail: ctx.TailN(oldB874ScreamCounters, 2)}.Apply(ctx)
		})),
		Triggered: []game.TriggeredAbility{
			effects.InterveningIf(effects.CondBoard{Name: "this card is exiled with a scream counter on it", Test: func(ctx *effects.Context) bool {
				return hasScream(ctx.Game, ctx.Source())
			}}, upkeep),
		},
	})
}

// oldB874ScreamCounters puts Tail.N scream counters on each card that reached
// exile. An on-disk key: never renamed, never reused.
var oldB874ScreamCounters = effects.CardTail("s82-old-b874/scream-counters", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		if err := ctx.Game.AddCounterByForEffect(ctx.Controller(), id, "scream", o.Tail.N); err != nil {
			return err
		}
	}
	return nil
})

// oldB874AllHallowsEveUpkeep removes a scream counter from the exiled card and,
// when it was the last, puts the card into its owner's graveyard and has every
// player return all the creature cards in their graveyard to the battlefield.
func oldB874AllHallowsEveUpkeep(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	c, ok := g.LookupCardForEffect(item.SourceCardID)
	if !ok || c.Counters["scream"] <= 0 {
		return nil
	}
	if err := g.AddCounterByForEffect(ctx.Controller(), item.SourceCardID, "scream", -1); err != nil {
		return err
	}
	if c, ok = g.LookupCardForEffect(item.SourceCardID); !ok || c.Counters["scream"] > 0 {
		return nil
	}
	if err := g.PutIntoGraveyardForEffect(item.SourceCardID); err != nil {
		return err
	}
	var ids []uuid.UUID
	for _, p := range g.Seats {
		if p == nil {
			continue
		}
		ids = append(ids, effects.GraveyardCardIDs(ctx, p.ID, func(c game.Card) bool { return c.IsCreature() })...)
	}
	if len(ids) == 0 {
		return nil
	}
	return effects.ReturnFromGraveyardTogether{Targets: ids}.Apply(ctx)
}
