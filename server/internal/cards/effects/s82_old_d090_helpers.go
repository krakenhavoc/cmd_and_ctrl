package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d090_helpers.go — Future Sight's time-counter targets (S82 gap batch
// d090, #5594).

// OldD090PermanentOrSuspendedCard is "target permanent or suspended card"
// (needCounter false) and "target permanent with a time counter on it or
// suspended card" (needCounter true), Clockspinning's clause: a permanent, or a
// card in exile that has suspend and a time counter on it (CR 702.62b). Mode
// "any" with no players lets the picker reach the battlefield and exile.
func OldD090PermanentOrSuspendedCard(label string, needCounter bool) *game.TargetSpec {
	return &game.TargetSpec{
		Mode:  "any",
		Label: label,
		Zones: []game.ZoneKind{game.ZoneBattlefield, game.ZoneExile},
		CardOK: func(_ *game.Game, _ uuid.UUID, c game.Card, zone game.ZoneKind) bool {
			switch zone {
			case game.ZoneBattlefield:
				return !needCounter || c.Counters[game.CounterTime] > 0
			case game.ZoneExile:
				return game.CardHasSuspend(c) && c.Counters[game.CounterTime] > 0
			}
			return false
		},
		Min: 1, Max: 1,
	}
}

// OldD090ChangeTimeCounters removes (delta < 0) up to -delta time counters from
// the mode's target or puts delta time counters on it, if it is still a legal
// target as the ability resolves (CR 608.2b). Removing more than it has removes
// them all.
func OldD090ChangeTimeCounters(item *game.StackItem, ctx *Context, delta int) error {
	t, ok := FirstTargetCard(item)
	if !ok || !ctx.IsTargetLegal(t) {
		return nil
	}
	if delta < 0 {
		have := CounterCountOn(ctx.Game, t.ID, game.CounterTime)
		if have == 0 {
			return nil
		}
		if -delta > have {
			delta = -have
		}
	}
	return ctx.Game.AddCounterByForEffect(item.Controller, t.ID, game.CounterTime, delta)
}

// OldD090YourCreaturesEachPreventNext is "Prevent the next N damage that would
// be dealt to each creature you control this turn": a shield on each creature
// you control as the effect resolves (CR 611.2c; a creature that arrives later
// is not shielded).
func OldD090YourCreaturesEachPreventNext(n int, label string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		var ids []uuid.UUID
		for _, c := range g.BattlefieldCardsForEffect() {
			if c.Controller == item.Controller && c.IsCreature() {
				ids = append(ids, c.InstanceID)
			}
		}
		for _, id := range ids {
			if err := (PreventNextDamage{Target: id, Amount: n, Label: label}).Apply(ctx.AsGroupMember()); err != nil {
				return err
			}
		}
		return nil
	}
}
