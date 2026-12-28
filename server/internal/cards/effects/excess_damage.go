package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// excess_damage.go — "is dealt excess noncombat damage" (CR 120.10),
// shared by Magmatic Galleon (a Treasure) and Fall of Cair Andros
// (amass Orcs X, X the excess).
//
// The engine judges excess as the damage lands and the event carries it
// (Event.ExcessDamage), so nothing here is worked out from the board: damage
// already marked, a planeswalker's loyalty, prevention, wither's counters
// and the source's deathtouch are all accounted for there. The helpers
// below read it for a card that deals the damage itself, and split it for
// one that sends the excess to the creature's controller instead.

// ExcessNoncombatDamageToOpponentCreature returns the excess noncombat
// damage that ev dealt to a creature `source`'s controller's opponents
// control, or zero when ev is not that.
func ExcessNoncombatDamageToOpponentCreature(ev game.Event, source *game.Card, g *game.Game) int {
	if ev.Kind != game.EventDealDamage || ev.Combat || ev.ExcessDamage <= 0 {
		return 0
	}
	target, ok := g.LookupCardForEffect(ev.Target)
	if !ok || !target.IsCreature() || !g.IsOpponent(source.Controller, target.Controller) {
		return 0
	}
	return ev.ExcessDamage
}

// DealDamageWithExcess is "this deals `amount` damage to that permanent.
// If excess damage was dealt this way": DamageWithExcessFrom, with the
// resolving object as the source.
func DealDamageWithExcess(ctx *Context, target uuid.UUID, amount int) (int, error) {
	return DamageWithExcessFrom(ctx, ctx.Source(), target, amount)
}

// DamageWithExcessFrom deals `amount` damage from `source` to `target` and
// returns the excess damage dealt (CR 120.10).
func DamageWithExcessFrom(ctx *Context, source, target uuid.UUID, amount int) (int, error) {
	if amount <= 0 {
		return 0, nil
	}
	defense := -1
	if c, ok := ctx.Game.LookupCardForEffect(target); ok && c.IsBattle() {
		defense = max(c.Counters[game.CounterDefense], 0)
	}
	cursor := B25LastEventSeq(ctx.Game)
	if err := (DealDamage{Source: source, Target: target, Amount: amount}).Apply(ctx); err != nil {
		return 0, err
	}
	excess := ExcessDamageDealtToAfter(ctx.Game, source, target, cursor)
	if defense >= 0 {
		// The engine's record covers creatures and planeswalkers.
		excess = max(excess, B27DamageDealtToAfter(ctx.Game, source, target, cursor)-defense)
	}
	return excess, nil
}

// ExcessDamageDealtToAfter is the excess damage `source` dealt the creature
// or planeswalker `target` since the event `after`, as the engine judged it
// when the damage landed: prevention has come off it, damage already marked
// and a planeswalker's loyalty count, and so does the source's deathtouch.
func ExcessDamageDealtToAfter(g *game.Game, source, target uuid.UUID, after uint64) int {
	total := 0
	for i := len(g.Events) - 1; i >= 0 && g.Events[i].Seq > after; i-- {
		if ev := g.Events[i]; ev.Kind == game.EventDealDamage && ev.Source == source && ev.Target == target {
			total += ev.ExcessDamage
		}
	}
	return total
}

// DamageExcessToControllerInstead is "<source> deals `amount` damage to that
// creature. Excess damage is dealt to that creature's controller instead":
// the split is made before any damage is dealt (CR 120.4a), and the two
// parts are one damage event. It returns the excess sent on.
func DamageExcessToControllerInstead(ctx *Context, source, target uuid.UUID, amount int) (int, error) {
	victim, ok := ctx.Game.LookupCardForEffect(target)
	if !ok || amount <= 0 {
		return 0, nil
	}
	excess := ctx.Game.ExcessOfDamageForEffect(source, target, amount)
	return excess, ctx.Game.DamageInstanceForEffect(func() error {
		if excess < amount {
			if err := (DealDamage{Source: source, Target: target, Amount: amount - excess}).Apply(ctx); err != nil {
				return err
			}
		}
		if excess > 0 {
			return DealDamage{Source: source, Target: victim.Controller, Amount: excess}.Apply(ctx)
		}
		return nil
	})
}
