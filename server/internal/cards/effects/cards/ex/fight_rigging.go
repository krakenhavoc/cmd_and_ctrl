package cardsex

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fight Rigging — Enchantment {2}{G}:
//
//	"Hideaway 5 (When this enchantment enters, look at the top five
//	 cards of your library, exile one face down, then put the rest on
//	 the bottom in a random order.)
//	 At the beginning of combat on your turn, put a +1/+1 counter on
//	 target creature you control. Then if you control a creature with
//	 power 7 or greater, you may play the exiled card without paying its
//	 mana cost."
//
// Rabble Rousing's shape (ADR 0091): the hidden card is the one THIS
// Fight Rigging hid, captured as the object as the trigger is built
// (CR 607.2a), and the free play is the same grant (PlayHiddenCard). The
// power check is made after the counter lands, so the counter itself
// can reach 7; it is the counter placement's continuation, because a
// placement can pause on a CR 616 prompt. With the target gone the
// counter is not put, but the check still happens (CR 608.2b).
//
// The row declares the check's 7 (Purpose.UnlocksAtPower, #7380), so a
// bot puts the counter on the creature it takes to 7.
//
// Simplification: a hidden spell may wait until later in the turn
// (effects.HiddenPlayCaveat).
const fightRiggingLabel = "Fight Rigging — put a +1/+1 counter on target creature you control"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "117d89b2-b4c0-4421-a631-37810c0e0969",
		Name:         "Fight Rigging",
		Completeness: effects.CompletenessCaveats,
		Caveats:      []string{effects.HiddenPlayCaveat},
		Triggered: []game.TriggeredAbility{
			effects.Hideaway("Fight Rigging", 5),
			{
				Watches:   []game.EventKind{game.EventStepBegan},
				AppliesTo: effects.StepBegan(game.StepBeginCombat, true),
				Key:       fightRiggingLabel,
				Targets:   effects.TargetCreature("target creature you control", effects.YouControl()),
				// #7380: the power check after the counter, so the bot
				// puts the counter where it reaches 7.
				Purpose: game.Purpose{UnlocksAtPower: 7},
				Build: func(_ game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) *game.StackItem {
					item := game.NewTriggeredItem(source, fightRiggingLabel)
					item.Params.Object = game.ObjectRef(game.ObjectRefOf(*source))
					return item
				},
				Effect: fightRiggingResolve,
			},
		},
	})
}

func fightRiggingResolve(g *game.Game, item *game.StackItem) error {
	controller := item.Controller
	ctx := effects.NewContext(g, item)
	// The exiled card Hideaway hid rides the tail as data: its instance and
	// the epoch of the object it was (CR 607.2a).
	ref := game.PermissionCardRef(item.Params.Object)
	offer := ctx.Tail(fightRiggingOffer)
	offer.Carry = []uuid.UUID{ref.ID}
	offer.N = ref.Epoch
	id, ok := effects.B16FirstLegalTargetCard(ctx)
	if !ok {
		return offer.Run(g, nil)
	}
	return g.AddCounterByKeyedForEffect(controller, id, game.CounterPlusOne, 1, offer)
}

// fightRiggingOffer is "if you control a creature with power 7 or greater,
// you may play the exiled card without paying its mana cost", checked once
// the counter has landed; Carry is the exiled card and N its epoch. An
// on-disk key: never renamed, never reused.
var fightRiggingOffer = game.RegisterTail("fight-rigging/offer", func(g *game.Game, o game.TailOutcome) error {
	if len(o.Tail.Carry) == 0 || !fightRiggingHasASevenPowerCreature(g, o.Tail.Player) {
		return nil
	}
	ref := game.PermissionCardRef(game.ObjectRef{ID: o.Tail.Carry[0], Epoch: o.Tail.N})
	effects.GrantHiddenPlay(g, o.Tail.Player, ref, "Fight Rigging — play the exiled card without paying its mana cost")
	return nil
})

func fightRiggingHasASevenPowerCreature(g *game.Game, controller uuid.UUID) bool {
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == controller && c.IsCreature() && c.CurrentPower() >= 7 {
			return true
		}
	}
	return false
}
