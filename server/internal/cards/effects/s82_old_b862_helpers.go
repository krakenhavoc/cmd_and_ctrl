package effects

import (
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b862_helpers.go — shared bodies for The Dark cards of S82 set OLD,
// batch 862 (#5638).

// S82OldB862AuraAttachedTo is "Aura attached to <a host>": an Aura on the
// battlefield whose host, read now, passes `host` (Miracle Worker's creature
// you control, Savaen Elves's land). An unattached Aura has no host and never
// passes; a host is read as it is, through the layers (CR 303.4).
func S82OldB862AuraAttachedTo(host func(caster uuid.UUID, h game.Card) bool) CardPredicate {
	return func(g *game.Game, caster uuid.UUID, c game.Card) bool {
		if !c.IsAura() {
			return false
		}
		h := g.AttachedHostOf(&c)
		return h != nil && host(caster, *h)
	}
}

// S82OldB862DestroyTheTarget is "destroy target <thing>" as an activated
// ability's whole body: a target that is gone or illegal is left alone
// (CR 608.2b).
func S82OldB862DestroyTheTarget(g *game.Game, item *game.StackItem) error {
	return DestroyTheTargetPermanent(item, NewContext(g, item))
}

// S82OldB862OpponentsPermanentsCount counts the permanents the controller's
// opponents control that pass `match`.
func S82OldB862OpponentsPermanentsCount(g *game.Game, controller uuid.UUID, match func(game.Card) bool) int {
	n := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if !g.SeesForEffect(controller, &c) {
			continue
		}
		if !g.IsOpponent(controller, c.Controller) || !match(c) {
			continue
		}
		if p := g.PlayerByIDForEffect(c.Controller); p == nil || p.Eliminated {
			continue
		}
		n++
	}
	return n
}

// S82OldB862NamelessRaceCap is Nameless Race's "the total number of white
// nontoken permanents your opponents control plus the total number of white
// cards in their graveyards": the most life its controller may pay as it
// enters. "White" is a word of the card's text (CR 612.2).
func S82OldB862NamelessRaceCap(g *game.Game, source *game.Card) int {
	white := source.TextColor("W")
	n := S82OldB862OpponentsPermanentsCount(g, source.Controller, func(c game.Card) bool {
		return c.HasColor(white) && !IsToken(c)
	})
	for _, p := range g.Seats {
		if p == nil || p.Eliminated || !g.IsOpponent(source.Controller, p.ID) || p.Graveyard == nil {
			continue
		}
		for _, c := range p.Graveyard.Cards {
			if c.HasColor(white) {
				n++
			}
		}
	}
	return n
}

// S82OldB862PayUpToAsEnters is Nameless Race's "As this creature enters, pay
// any amount of life. The amount you pay can't be more than <cap>": Minion of
// the Wastes's prompt (PayAnyAmountOfLifeAsEnters) with the ceiling the
// card names, the smaller of that and the controller's life total. Nobody is
// asked when the ceiling is 0, and the creature enters with 0 life paid.
func S82OldB862PayUpToAsEnters(label string, capOf func(g *game.Game, source *game.Card) int) func(*game.Card, *Context) error {
	return func(card *game.Card, ctx *Context) error {
		id := card.InstanceID
		goal := 0
		ceiling := capOf(ctx.Game, card)
		if p := ctx.Game.PlayerByIDForEffect(card.Controller); p != nil {
			goal = S82OldB769PayGoal(p.Life)
		}
		return ctx.Game.QueueChooseNumberForEffect(game.ChooseNumber{
			Chooser:  card.Controller,
			Source:   id,
			Resource: game.PayResourceLife,
			Max:      ceiling,
			CapLife:  true,
			Goal:     min(goal, ceiling),
			Unit:     game.PayAmountPower,
			Question: label + " — pay any amount of life (at most " + strconv.Itoa(ceiling) + ")",
			Branch:   game.NumberBranch{Then: StoreChosenNumber, Carry: []uuid.UUID{card.Controller}},
		})
	}
}
