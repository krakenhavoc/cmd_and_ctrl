package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d007_helpers.go — shapes Torment's gap batch d007 (#5612) needs
// shared or registered once. Its own file, as #231 asks of a batch.

// OldD007RemoveMinusOneCountersBody is the delayed half of Shambling Swarm:
// "For each -1/-1 counter you put on a creature this way, remove a -1/-1
// counter from that creature at the beginning of the next end step." It names
// the creature as the OBJECT it was (CR 400.7) and takes the count from
// Params.Amount; a creature with fewer counters than that loses the ones it
// has (CR 122.1), and one that has left is nothing to remove from.
var OldD007RemoveMinusOneCountersBody = game.DelayedBody("shambling-swarm/remove-minus-one-counters", oldD007RemoveMinusOneCounters)

func oldD007RemoveMinusOneCounters(g *game.Game, _ *game.StackItem, p game.EffectParams) error {
	c, ok := g.LookupCardForEffect(p.Object.ID)
	if !ok || c.ObjectEpoch != p.Object.Epoch {
		return nil
	}
	if z := g.FindCardZoneForEffect(p.Object.ID); z == nil || z.Kind != game.ZoneBattlefield {
		return nil
	}
	n := min(p.Amount, c.Counters[game.CounterMinusOne])
	if n <= 0 {
		return nil
	}
	return g.AddCounterForEffect(p.Object.ID, game.CounterMinusOne, -n)
}

// OldD007PutDividedMinusOneCountersUntilEndStep is Shambling Swarm's whole
// clause: the divided -1/-1 counters go on (PutDividedCounters), and for each
// target that got some a delayed trigger removes as many at the beginning of
// the next end step. Each counter put "this way" is counted as it lands.
func OldD007PutDividedMinusOneCountersUntilEndStep(label string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		shares := map[uuid.UUID]int{}
		for _, t := range ctx.LegalTargets() {
			if t.Kind == game.TargetCard && item.Distribution[t.ID] > 0 {
				shares[t.ID] = item.Distribution[t.ID]
			}
		}
		if err := PutDividedCounters(ctx, game.CounterMinusOne); err != nil {
			return err
		}
		for _, t := range ctx.LegalTargets() {
			n := shares[t.ID]
			if n <= 0 {
				continue
			}
			c, ok := g.LookupCardForEffect(t.ID)
			if !ok {
				continue
			}
			if err := (ScheduleDelayedTrigger{
				Label:  label,
				Cards:  []uuid.UUID{t.ID},
				Body:   OldD007RemoveMinusOneCountersBody,
				Params: game.EffectParams{Object: game.ObjectRef{ID: t.ID, Epoch: c.ObjectEpoch}, Amount: n},
			}).Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	}
}
