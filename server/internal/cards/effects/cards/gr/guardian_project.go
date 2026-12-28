package cardsgr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Guardian Project — Enchantment {3}{G} (EDHREC rank 321):
//
//	"Whenever a nontoken creature you control enters, if it doesn't
//	 have the same name as another creature you control or a creature
//	 card in your graveyard, draw a card."
//
// The singleton format's Glimpse of Nature: in Commander every
// nontoken creature is a fresh name, so it reads "whenever a
// nontoken creature you control enters, draw a card" — the clause
// exists to stop token and clone decks abusing it.
//
// The name check is an intervening "if" (CR 603.4): the creature is
// compared with every OTHER creature its controller controls and every
// creature card in their graveyard as it enters and again as the ability
// resolves. By then a creature that has left is compared by the name it
// last had (CR 608.2h), and its own card is no longer it: in the
// graveyard, or back on the battlefield as a new object, it shares its
// name and there is no card (the printed rulings).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4f9e07ae-6341-4b46-9f77-f17ab659d266",
		Name:         "Guardian Project",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.InterveningIf(guardianProjectFreshName, effects.WithEntryNontoken(effects.WithEntryCreature(effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := effects.EnteredUnderYourControl(ev, source, g, false)
				if !ok || !c.IsCreature() || effects.IsToken(c) {
					return false
				}
				return !guardianProjectNameIsShared(g, source.Controller, game.ObjectRef{ID: c.InstanceID, Epoch: c.ObjectEpoch},
					func(other game.Card) bool { return game.NamesShared(c, other) })
			}, "Guardian Project — draw a card", effects.Do(effects.DrawCards{N: 1})), true))),
				// #6719: a card for each nontoken creature that enters
				// under its control (ADR 0241), so an opponent's Project
				// is priced as the draw engine it is.
				game.Purpose{Fires: game.FiresCreatureEnters, Draws: 1}),
		},
	})
}

// guardianProjectFreshName is the "if" as the ability resolves. It reads
// names only, and declares that (#9901), so the trigger-order check
// doesn't take a draw or a token of another name to change it.
var guardianProjectFreshName = guardianProjectFresh{}

type guardianProjectFresh struct{}

func (guardianProjectFresh) Holds(ctx *effects.Context) bool {
	obj := ctx.Trigger().Object
	entered, ok := ctx.TriggeringPermanent()
	return ok && !guardianProjectNameIsShared(ctx.Game, ctx.Controller(), obj.Ref(),
		func(other game.Card) bool { return game.CharacteristicSharesName(entered.Characteristic, other) })
}

func (guardianProjectFresh) Condition() (game.FootprintStep, bool) {
	return effects.CondStep(game.FootprintCondEnteredNameUnshared, 0), true
}

// guardianProjectNameIsShared reports whether another creature `you`
// control, or a creature card in your graveyard, shares the name of the
// creature that entered as the object `entered`.
func guardianProjectNameIsShared(g *game.Game, you uuid.UUID, entered game.ObjectRef, shares func(game.Card) bool) bool {
	for _, other := range g.BattlefieldCardsForEffect() {
		if other.InstanceID == entered.ID && other.ObjectEpoch == entered.Epoch {
			continue
		}
		if other.Controller == you && other.IsCreature() && shares(other) {
			return true
		}
	}
	p := g.PlayerByIDForEffect(you)
	if p == nil || p.Graveyard == nil {
		return false
	}
	for _, c := range p.Graveyard.Cards {
		if c.IsCreature() && shares(c) {
			return true
		}
	}
	return false
}
