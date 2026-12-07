package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam7_09_augment.go — the card-side half of host and augment
// (S7-09, #6479; the engine half and the rules are in game/augment.go).
//
// A host declares its "When this creature enters, [effect]" row with
// HostETB. An augment card declares two things: its activated ability,
// Augment(cost), and its incomplete triggered ability, the trigger
// condition with no effect, with one of the AugmentWhen builders on
// Spec.AugmentTrigger and Spec.AugmentText. The combined creature's
// trigger is built by the engine from the two.

// HostETB marks a host's "When this creature enters, [effect]" row: the
// ability an augment card completes (game.TriggeredAbility.HostEffect).
func HostETB(t game.TriggeredAbility) game.TriggeredAbility {
	t.HostEffect = true
	return t
}

// IsHost matches a host: a creature with the Host supertype.
func IsHost() CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
		return game.IsHostPtr(&c)
	}
}

// TargetHost is "target host".
func TargetHost() *game.TargetSpec {
	return TargetCreature("target host", IsHost())
}

// Augment is "Augment {cost} ({cost}, Reveal this card from your hand:
// Combine it with target host. Augment only as a sorcery.)": an activated
// ability that works from the hand, with the reveal as part of its cost
// (the Forecast shape) and sorcery timing. As it resolves, the card is
// combined with the host if it is still in its owner's hand and the host
// is still a legal target (CR 608.2b); otherwise nothing happens.
func Augment(cost string) ActivatedAbility {
	return ActivatedAbility{
		Label:        game.AugmentKey + " " + cost + " (" + cost + ", Reveal this card from your hand: Combine it with target host. Augment only as a sorcery.)",
		Zones:        []game.ZoneKind{game.ZoneHand},
		Cost:         Plus(ManaCost(cost), game.AbilityCost{RevealThis: true}),
		Targets:      TargetHost(),
		SorcerySpeed: true,
		Effect: func(g *game.Game, item *game.StackItem) error {
			ctx := NewContext(g, item)
			id, ok := B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			g.CombineAugmentForEffect(item.Controller, item.SourceCardID, id)
			return nil
		},
	}
}

// CombineFromGraveyard is "{cost}: Combine this card from your graveyard
// with target host." (Zombified, S8-24): an activated ability that works
// from the graveyard, at any time its controller could activate one. As
// it resolves, the card is combined with the host if it is still in that
// graveyard and the host is still a legal target (CR 608.2b).
func CombineFromGraveyard(cost string) ActivatedAbility {
	return ActivatedAbility{
		Label:   cost + ": Combine this card from your graveyard with target host.",
		Zones:   []game.ZoneKind{game.ZoneGraveyard},
		Cost:    ManaCost(cost),
		Targets: TargetHost(),
		Effect: func(g *game.Game, item *game.StackItem) error {
			id, ok := B16FirstLegalTargetCard(NewContext(g, item))
			if !ok {
				return nil
			}
			g.CombineAugmentFromGraveyardForEffect(item.Controller, item.SourceCardID, id)
			return nil
		},
	}
}

// AugmentTrigger is the shape of Spec.AugmentTrigger: it completes a
// host's HostETB row with the augment's condition.
type AugmentTrigger = func(host game.TriggeredAbility, label string) game.TriggeredAbility

// AugmentWhen is an augment's trigger condition "Whenever [event]," or
// "At the beginning of [step],": the host's row watches `kinds` and
// triggers when `when` holds, in place of its own "enters" condition.
func AugmentWhen(kinds []game.EventKind, when When) AugmentTrigger {
	return func(h game.TriggeredAbility, _ string) game.TriggeredAbility {
		h.Watches = append([]game.EventKind(nil), kinds...)
		h.AppliesTo = when
		return h
	}
}

// AugmentWhenYouAttackWithTwoOrMore is "Whenever you attack with two or
// more creatures,": once per declaration of attackers, by the combined
// creature's controller.
func AugmentWhenYouAttackWithTwoOrMore() AugmentTrigger {
	return func(h game.TriggeredAbility, label string) game.TriggeredAbility {
		h.Watches = []game.EventKind{game.EventAttack}
		h.OncePerBatch = true
		h.AppliesTo = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
			return ev.Actor == source.Controller && B16PlayerAttackedWithAtLeast(ev, source, g, 2, label)
		}
		return h
	}
}

// AugmentAtEachEndStepIfAnOpponentLost is "At the beginning of each end
// step, if an opponent lost N or more life this turn,": the intervening
// "if" is checked as the ability triggers and again as it resolves
// (CR 603.4).
func AugmentAtEachEndStepIfAnOpponentLost(n int) AugmentTrigger {
	return func(h game.TriggeredAbility, _ string) game.TriggeredAbility {
		h.Watches = []game.EventKind{game.EventBeginEndStep}
		h.AppliesTo = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
			return B15EndStepBegan(ev) && b06AnOpponentLostAtLeastThisTurn(g, source.Controller, n)
		}
		return InterveningIf(CondAnOpponentLostAtLeast{N: n}, h)
	}
}

// CondAnOpponentLostAtLeast is "if an opponent lost N or more life this
// turn": one opponent's own tally, not the table's sum.
type CondAnOpponentLostAtLeast struct{ N int }

func (c CondAnOpponentLostAtLeast) Holds(ctx *Context) bool {
	return b06AnOpponentLostAtLeastThisTurn(ctx.Game, ctx.Controller(), max(c.N, 1))
}

// Condition declares no footprint: the declared condition kinds read "an
// opponent lost life", not a per-opponent threshold.
func (CondAnOpponentLostAtLeast) Condition() (game.FootprintStep, bool) {
	return game.FootprintStep{}, false
}

// ANontokenCreatureEntered is "a nontoken creature enters": anyone's,
// this one included.
func ANontokenCreatureEntered(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventETB || ev.CardID == uuid.Nil {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.IsCreature() && !IsToken(c)
}
