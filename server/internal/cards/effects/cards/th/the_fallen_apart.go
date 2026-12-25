package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Fallen Apart — Creature — Zombie {2}{B}{B}, 4/4 (Unhinged, S82 #6479):
//
//	"This creature enters with two arms and two legs.
//	 Whenever damage is dealt to this creature, remove an arm or a leg from it.
//	 This creature can't attack if it has no legs and can't block if it has no
//	 arms."
//
// Arms and legs are counters named "arm" and "leg" (the card calls them
// body parts the creature has, which is what a counter is: a mark on the
// permanent that the rules can add, remove and count). The damage trigger is
// one per batch of damage (CR 120.3, 603.2), and its controller chooses which
// to remove when it has both; with only one kind there is nothing to choose,
// with neither the trigger does nothing (CR 609.3). The two "can't" clauses
// are statics that read the creature's own counters as the layers run, so they
// bite the moment the last leg or arm comes off.
const (
	fallenApartArm = "arm"
	fallenApartLeg = "leg"
)

var fallenApartRemoved = effects.OptionPickThen("option-pick/the-fallen-apart-remove-a-body-part", func(ctx *effects.Context, r game.OptionPicked) error {
	if r.Option == nil || len(r.Carry) == 0 || !effects.OnBattlefield(ctx.Game, r.Carry[0]) {
		return nil
	}
	kind := fallenApartLeg
	if r.Index == 0 {
		kind = fallenApartArm
	}
	return effects.AddCounter{Target: r.Carry[0], Kind: kind, N: -1}.Apply(ctx)
})

func init() {
	remove := func(g *game.Game, item *game.StackItem) error {
		c, ok := g.LookupCardForEffect(item.SourceCardID)
		if !ok || !effects.OnBattlefield(g, item.SourceCardID) || effects.SourceIsNewObject(g, item) {
			return nil
		}
		ctx := effects.NewContext(g, item)
		arms, legs := c.Counters[fallenApartArm] > 0, c.Counters[fallenApartLeg] > 0
		switch {
		case arms && legs:
			return effects.PickOption{
				Question: "The Fallen Apart — remove an arm or a leg",
				Options:  []game.ChoiceOption{{Label: "Remove an arm"}, {Label: "Remove a leg"}},
				ThenKey:  fallenApartRemoved,
				Carry:    []uuid.UUID{item.SourceCardID},
				WithItem: true,
			}.Apply(ctx)
		case arms:
			return effects.AddCounter{Target: item.SourceCardID, Kind: fallenApartArm, N: -1}.Apply(ctx)
		case legs:
			return effects.AddCounter{Target: item.SourceCardID, Kind: fallenApartLeg, N: -1}.Apply(ctx)
		}
		return nil
	}
	cantWithout := func(label, counter string, r game.Restriction) game.StaticAbility {
		return game.StaticAbility{
			Label:     label,
			Layer:     game.Layer6Ability,
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, target *game.Card, _ *game.Game, _ *game.Card) {
				if target.Counters[counter] <= 0 {
					c.Restrictions |= r
				}
			},
		}
	}
	// One replacement for both clauses' counters, so the controller is never
	// asked to order two replacement effects that cannot interact (CR 616.1).
	enters := effects.B10EntersWithCounters(fallenApartArm, 2, "The Fallen Apart enters with two arms and two legs")
	enters.Replace = func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
		ev.AddCounterAtETB(fallenApartArm, 2)
		ev.AddCounterAtETB(fallenApartLeg, 2)
		return nil
	}
	// Two kinds of counter are no one declared change.
	enters.Modification = game.ReplacementModification{}
	effects.Register(effects.Spec{
		OracleID:     "bf622291-d6c5-4a8c-b3c3-81d73b6306f7",
		Name:         "The Fallen Apart",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{enters},
		Triggered: []game.TriggeredAbility{
			effects.NoPayoffWhenDamaged(effects.Cmdr2B08EnrageTrigger("The Fallen Apart — remove an arm or a leg from it", remove)),
		},
		Static: []game.StaticAbility{
			cantWithout("This creature can't attack if it has no legs.", fallenApartLeg, game.CantAttack),
			cantWithout("This creature can't block if it has no arms.", fallenApartArm, game.CantBlock),
		},
	})
}
