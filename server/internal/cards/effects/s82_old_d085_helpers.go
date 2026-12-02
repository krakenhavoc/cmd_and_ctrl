package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d085_helpers.go — the shared parts of Planar Chaos gap batch d085
// (#5595): time counters put on and removed from permanents and suspended
// cards (Timebender, Timecrafting, Dust of Moments), and the counters-as-
// size line of a vanishing creature (Tidewalker).

// OldD085SuspendedCardOK is "suspended card" (CR 702.62b): a card in exile
// that has suspend and a time counter on it.
func OldD085SuspendedCardOK(c game.Card, zone game.ZoneKind) bool {
	return zone == game.ZoneExile && game.CardHasSuspend(c) && c.Counters[game.CounterTime] > 0
}

// OldD085PermanentOrSuspendedCard is "target permanent or suspended card".
// withCounter narrows the permanent to "with a time counter on it" (the
// second mode of Timebender, Timecrafting).
func OldD085PermanentOrSuspendedCard(withCounter bool) *game.TargetSpec {
	label := "target permanent or suspended card"
	if withCounter {
		label = "target permanent with a time counter on it or suspended card"
	}
	return &game.TargetSpec{
		Mode:  "any",
		Label: label,
		Zones: []game.ZoneKind{game.ZoneBattlefield, game.ZoneExile},
		CardOK: func(_ *game.Game, _ uuid.UUID, c game.Card, zone game.ZoneKind) bool {
			if zone == game.ZoneBattlefield {
				return !withCounter || c.Counters[game.CounterTime] > 0
			}
			return OldD085SuspendedCardOK(c, zone)
		},
		Min: 1, Max: 1,
	}
}

// OldD085RemoveTimeCounters removes up to n time counters from the object
// as it is now (CR 122.1: counters that are not there are not removed).
func OldD085RemoveTimeCounters(ctx *Context, id uuid.UUID, n int) error {
	c, ok := ctx.Game.LookupCardForEffect(id)
	if !ok {
		return nil
	}
	n = min(n, c.Counters[game.CounterTime])
	if n <= 0 {
		return nil
	}
	return ctx.Game.AddCounterByForEffect(ctx.Controller(), id, game.CounterTime, -n)
}

// OldD085PutTimeCounters puts n time counters on the object.
func OldD085PutTimeCounters(ctx *Context, id uuid.UUID, n int) error {
	if n <= 0 {
		return nil
	}
	if _, ok := ctx.Game.LookupCardForEffect(id); !ok {
		return nil
	}
	return ctx.Game.AddCounterByForEffect(ctx.Controller(), id, game.CounterTime, n)
}

// OldD085TimeCounterModes is the two bullets shared by Timebender (two
// counters) and Timecrafting (X counters): remove that many from target
// permanent or suspended card, or put that many on target permanent with a
// time counter on it or suspended card.
func OldD085TimeCounterModes(removeLabel, putLabel string, amount func(ctx *Context) int) *game.ModeSpec {
	return ChooseOne(
		ModeDoing(removeLabel, OldD085PermanentOrSuspendedCard(false),
			func(_ *game.StackItem, ctx *Context, occ int) error {
				t, ok := ModeTarget(ctx, occ)
				if !ok || t.Kind != game.TargetCard {
					return nil
				}
				return OldD085RemoveTimeCounters(ctx, t.ID, amount(ctx))
			}),
		ModeDoing(putLabel, OldD085PermanentOrSuspendedCard(true),
			func(_ *game.StackItem, ctx *Context, occ int) error {
				t, ok := ModeTarget(ctx, occ)
				if !ok || t.Kind != game.TargetCard {
					return nil
				}
				return OldD085PutTimeCounters(ctx, t.ID, amount(ctx))
			}),
	)
}

// OldD085EachTimeCounterObject lists every permanent and every suspended card
// as an instruction begins (Dust of Moments); withCounter drops the
// permanents without a time counter.
func OldD085EachTimeCounterObject(g *game.Game, withCounter bool) []uuid.UUID {
	var ids []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if !withCounter || c.Counters[game.CounterTime] > 0 {
			ids = append(ids, c.InstanceID)
		}
	}
	if g.Exile != nil {
		for _, c := range g.Exile.Cards {
			if OldD085SuspendedCardOK(c, game.ZoneExile) {
				ids = append(ids, c.InstanceID)
			}
		}
	}
	return ids
}

// OldD085TimeCountersPT is "power and toughness are each equal to the number
// of time counters on it" (Tidewalker): a characteristic-defining ability
// (CR 604.3, layer 7a).
func OldD085TimeCountersPT(label string) game.StaticAbility {
	return game.StaticAbility{
		Layer:     game.Layer7PT,
		SubLayer:  game.SubLayer7A_CDA,
		Label:     label,
		AppliesTo: SelfOnly,
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
			n := source.Counters[game.CounterTime]
			c.Power, c.Toughness = n, n
		},
	}
}

// OldD085IslandsYouControl counts the Islands the entering permanent's
// controller has (Tidewalker's "a time counter on it for each Island you
// control").
func OldD085IslandsYouControl(g *game.Game, src *game.Card) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == src.Controller && c.HasSubtype(src.TextSubtype("Island")) {
			n++
		}
	}
	return n
}

// OldD085TargetBlocksThis is "Target creature blocks this creature this turn
// if able" (Torchling): the chosen creature must block the ability's source
// if it can (CR 509.1c), both checked as the ability resolves (CR 608.2b).
func OldD085TargetBlocksThis(label string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		t, ok := ctx.ClauseTarget(0)
		if !ok || t.Kind != game.TargetCard || !OnBattlefield(g, item.SourceCardID) || SourceIsNewObject(g, item) {
			return nil
		}
		ref, ok := g.PermanentRefForEffect(item.SourceCardID)
		if !ok {
			return nil
		}
		return BlocksAttackerUntilEOT{Blocker: t.ID, Attacker: ref, Label: label}.Apply(ctx)
	}
}

// OldD085SpellTargetingOnlyThis is "target spell that targets only this
// creature" (Torchling), Silver Wyvern's clause on a spell.
func OldD085SpellTargetingOnlyThis() *game.TargetSpec {
	spec := TargetSpell("target spell that targets only this creature")
	spec.ItemTargetsOnlySource = true
	return spec
}

// OldD085LastTimeCounterRemoved is "when the last time counter is removed
// from this card": the counter event on the source that took its count to
// zero from more than zero.
func OldD085LastTimeCounterRemoved(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	return ev.Target == source.InstanceID && ev.Label == game.CounterTime &&
		ev.Amount == 0 && g.CounterCountBeforeForEffect(ev) > 0
}
