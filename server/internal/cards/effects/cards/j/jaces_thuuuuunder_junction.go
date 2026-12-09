package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Jace's Thuuuuunder Junction — Plane — Thunder Junction (Unknown Event
// playtest planes, S82 GAP11 k006, seam S11-06, #6479):
//
//	"When you planeswalk here, exile all outlaws until the game leaves this
//	 plane. (Assassins, Mercenaries, Pirates, Rogues, and Warlocks are
//	 outlaws.)
//	 Players can't commit crimes. (Targeting opponents, anything they
//	 control, and/or cards in their graveyards is a crime.)
//	 Whenever chaos ensues, put a +1/+1 counter on each creature you control,
//	 then put an additional +1/+1 counter on those creatures for each outlaw
//	 card exiled with this plane."
//
// A plane (ADR 0216 §6). "Exile all outlaws" is every permanent with an
// outlaw creature type (CR 700.12), exiled together and linked to this plane
// (CR 607.2a), each with an "until" return (CR 610.3) watching the planeswalk
// that takes the game away from this plane (CR 901.11b); a plane already gone
// by the time the trigger resolves exiles nothing (CR 610.3b). "Players
// can't commit crimes" is the catalog rule PlayersCantCommitCrimes, read live
// from the command zone (CR 901.7): no target that would be a crime (CR
// 700.13) can be chosen as a spell is cast, an ability is activated or a
// trigger is put on the stack, and nothing is re-judged at resolution. The
// chaos ability (CR 311.7) puts one counter on each creature you control and
// then, on those same creatures, one more for each outlaw card still exiled
// with this plane.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:                "696d5111-6549-4155-a79a-5d72a70f1174",
		Name:                    "Jace's Thuuuuunder Junction",
		Completeness:            effects.CompletenessFull,
		PlayersCantCommitCrimes: true,
		Triggered: []game.TriggeredAbility{
			// ADR 0126: a mass exile of every outlaw, whoever controls it
			// (CR 700.12: an object with an outlaw creature type, so a
			// Kindred permanent too), until the game leaves the plane.
			effects.TriggerWithPurpose(effects.WhenYouPlaneswalkToThis(jacesThunderJunctionExileKey, jacesThunderJunctionExile),
				game.Purpose{Sweep: game.Sweep{Matches: game.SweepNonlandPermanents, How: game.SweepExile, Partial: true}}),
			effects.WheneverChaosEnsues("Jace's Thuuuuunder Junction — put a +1/+1 counter on each creature you control, then an additional +1/+1 counter on those creatures for each outlaw card exiled with this plane",
				jacesThunderJunctionChaos),
		},
	})
}

const jacesThunderJunctionExileKey = "Jace's Thuuuuunder Junction — exile all outlaws until the game leaves this plane"

// jacesThunderJunctionLeft is "the game leaves this plane": the planeswalk
// away from the plane the record was made by (CR 901.11b). An on-disk key:
// never renamed, never reused.
var jacesThunderJunctionLeft = game.DelayedCondition("jaces-thuuuuunder-junction/left-plane",
	func(ev game.Event, dt *game.DelayedTrigger, _ *game.Game, _ game.EffectParams) bool {
		return ev.Kind == game.EventPlaneswalkFrom && ev.CardID == dt.SourceCardID
	})

func jacesThunderJunctionUntil(item *game.StackItem) game.UntilReturn {
	return game.UntilReturn{
		Controller:   item.Controller,
		SourceCardID: item.SourceCardID,
		Label:        "Jace's Thuuuuunder Junction — the exiled outlaw returns when the game leaves this plane",
		On:           []game.EventKind{game.EventPlaneswalkFrom},
		Condition:    jacesThunderJunctionLeft,
	}
}

func jacesThunderJunctionExile(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	if g.UntilEventHappenedForEffect(jacesThunderJunctionUntil(item), item) {
		return nil
	}
	src, ok := ctx.SourceRef()
	if !ok {
		return nil
	}
	outlaw := effects.Outlaw()
	var ids []uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if outlaw(g, item.Controller, c) {
			ids = append(ids, c.InstanceID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	return g.ExileLinkedKeyedForEffect(src, ids, ctx.ItemTail(jacesThunderJunctionRecord))
}

// jacesThunderJunctionRecord records each exiled outlaw's return. An
// on-disk key: never renamed, never reused.
var jacesThunderJunctionRecord = effects.CardTail("jaces-thuuuuunder-junction/record-returns", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		ctx.Game.ScheduleUntilReturnForEffect(id, jacesThunderJunctionUntil(ctx.Item))
	}
	return nil
})

func jacesThunderJunctionChaos(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	var ids []uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Controller == item.Controller && c.IsCreature() {
			ids = append(ids, c.InstanceID)
		}
	}
	then := ctx.ItemTail(jacesThunderJunctionMore)
	then.Carry = append([]uuid.UUID(nil), ids...)
	return effects.AvB24PutCountersOnEachThen(ctx, ids, "+1/+1", 1, then)
}

// jacesThunderJunctionMore is "then put an additional +1/+1 counter on
// those creatures for each outlaw card exiled with this plane": Carry is
// the creatures the first counter went to. An on-disk key: never renamed,
// never reused.
var jacesThunderJunctionMore = effects.CardTail("jaces-thuuuuunder-junction/additional-counters", func(ctx *effects.Context, o game.TailOutcome) error {
	n := jacesThunderJunctionOutlawsExiled(ctx)
	return effects.AvB24PutCountersOnEachThen(ctx, o.Tail.Carry, "+1/+1", n, game.KeyedTail{})
})

// jacesThunderJunctionOutlawsExiled counts the outlaw cards in exile linked
// to this plane object by its planeswalk ability (CR 607.2a): a planeswalk
// away returned them, and a plane walked to again is a new object (CR
// 901.7a) with nothing exiled with it.
func jacesThunderJunctionOutlawsExiled(ctx *effects.Context) int {
	src, ok := ctx.SourceRef()
	if !ok {
		return 0
	}
	outlaw := effects.Outlaw()
	n := 0
	for _, c := range ctx.Game.ExiledWithRowForEffect(game.PermissionCardRef(src), game.AbilitySlotTriggered, jacesThunderJunctionExileKey) {
		if outlaw(ctx.Game, ctx.Controller(), *c) {
			n++
		}
	}
	return n
}
